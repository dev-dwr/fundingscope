package exchange

import (
	"testing"
	"time"
)

func TestParseHyperliquidPayments(t *testing.T) {
	// Arrange: the time has 76 extra milliseconds, like the real data.
	data := []byte(`[{"coin": "BTC", "fundingRate": "0.0000125", "time": 1798387200076}]`)
	want := Payment{PaidAt: time.Unix(1798387200, 0), Rate: 0.0000125}

	// Act
	got, err := parseHyperliquidPayments(data)

	// Assert
	checkOnePayment(t, got, err, want)
}

func TestParseBinancePayments(t *testing.T) {
	// Arrange
	data := []byte(`[{"symbol": "BTCUSDT", "fundingRate": "0.00008", "fundingTime": 1798387200000}]`)
	want := Payment{PaidAt: time.Unix(1798387200, 0), Rate: 0.00008}

	// Act
	got, err := parseBinancePayments(data)

	// Assert
	checkOnePayment(t, got, err, want)
}

func TestParseBybitPayments(t *testing.T) {
	// Arrange
	data := []byte(`{"retCode": 0, "result": {"list": [
		{"symbol": "BTCUSDT", "fundingRate": "0.00001005", "fundingRateTimestamp": "1798473600000"}
	]}}`)
	want := Payment{PaidAt: time.Unix(1798473600, 0), Rate: 0.00001005}

	// Act
	got, err := parseBybitPayments(data)

	// Assert
	checkOnePayment(t, got, err, want)
}

func TestParseOKXPayments_UsesRealizedRate(t *testing.T) {
	// Arrange: the two rates differ, so we see which one is used.
	data := []byte(`{"code": "0", "data": [
		{"instId": "BTC-USDT-SWAP", "fundingRate": "0.5", "realizedRate": "0.25", "fundingTime": "1798473600000"}
	]}`)
	want := Payment{PaidAt: time.Unix(1798473600, 0), Rate: 0.25}

	// Act
	got, err := parseOKXPayments(data)

	// Assert
	checkOnePayment(t, got, err, want)
}

func TestParseBitgetPayments(t *testing.T) {
	// Arrange
	data := []byte(`{"code": "00000", "data": [
		{"symbol": "BTCUSDT", "fundingRate": "-0.000034", "fundingTime": "1798473600000"}
	]}`)
	want := Payment{PaidAt: time.Unix(1798473600, 0), Rate: -0.000034}

	// Act
	got, err := parseBitgetPayments(data)

	// Assert
	checkOnePayment(t, got, err, want)
}

func TestParseGatePayments(t *testing.T) {
	// Arrange: Gate sends seconds, not milliseconds.
	data := []byte(`[{"r": "-0.0000504", "t": 1798185600}]`)
	want := Payment{PaidAt: time.Unix(1798185600, 0), Rate: -0.0000504}

	// Act
	got, err := parseGatePayments(data)

	// Assert
	checkOnePayment(t, got, err, want)
}

// checkOnePayment fails the test unless got holds exactly the wanted payment.
func checkOnePayment(t *testing.T, got []Payment, err error, want Payment) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || !got[0].PaidAt.Equal(want.PaidAt) || got[0].Rate != want.Rate {
		t.Errorf("got %+v, want only %+v", got, want)
	}
}
