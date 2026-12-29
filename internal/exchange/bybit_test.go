package exchange

import "testing"

func TestParseBybit(t *testing.T) {
	// Arrange
	data := []byte(`{"retCode": 0, "result": {"list": [
		{"symbol": "BTCUSDT", "fundingRate": "0.00008", "fundingIntervalHour": "8", "singleOpenInterestValue": "9000000.5", "markPrice": "90000"},
		{"symbol": "BTCUSDT-26MAR27", "fundingRate": "", "fundingIntervalHour": ""}
	]}}`)
	want := Market{Symbol: "BTC", Contract: "BTCUSDT", HourlyRate: 0.00001, MarkPrice: 90000, OpenInterestUSD: 9000000.5}

	// Act
	got, err := parseBybit(data)

	// Assert
	checkOneMarket(t, got, err, want)
}

func TestParseBybit_ErrorCode(t *testing.T) {
	// Arrange
	data := []byte(`{"retCode": 10006, "retMsg": "Too many visits!"}`)

	// Act
	_, err := parseBybit(data)

	// Assert
	if err == nil {
		t.Error("expected an error, got nil")
	}
}

func TestParseBybit_NoOpenInterest(t *testing.T) {
	// Arrange
	data := []byte(`{"retCode": 0, "result": {"list": [
		{"symbol": "BTCUSDT", "fundingRate": "0.00008", "fundingIntervalHour": "8", "singleOpenInterestValue": ""}
	]}}`)
	want := Market{Symbol: "BTC", Contract: "BTCUSDT", HourlyRate: 0.00001}

	// Act
	got, err := parseBybit(data)

	// Assert
	checkOneMarket(t, got, err, want)
}
