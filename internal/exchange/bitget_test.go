package exchange

import "testing"

func TestParseBitget(t *testing.T) {
	// Arrange
	data := []byte(`{"code": "00000", "data": [
		{"symbol": "BTCUSDT", "fundingRate": "-0.00008", "fundingRateInterval": "8"}
	]}`)
	want := Market{Symbol: "BTC", Contract: "BTCUSDT", HourlyRate: -0.00001}

	// Act
	got, err := parseBitget(data, nil)

	// Assert
	checkOneMarket(t, got, err, want)
}

func TestParseBitget_ErrorCode(t *testing.T) {
	// Arrange
	data := []byte(`{"code": "429", "msg": "too many requests"}`)

	// Act
	_, err := parseBitget(data, nil)

	// Assert
	if err == nil {
		t.Error("expected an error, got nil")
	}
}

func TestParseBitget_OpenInterestCountsOneSide(t *testing.T) {
	// Arrange: 200 coins at 90000 dollars, longs and shorts together.
	rates := []byte(`{"code": "00000", "data": [
		{"symbol": "BTCUSDT", "fundingRate": "0.00008", "fundingRateInterval": "8"}
	]}`)
	tickers := []byte(`{"code": "00000", "data": [
		{"symbol": "BTCUSDT", "holdingAmount": "200", "markPrice": "90000"}
	]}`)
	want := Market{Symbol: "BTC", Contract: "BTCUSDT", HourlyRate: 0.00001, OpenInterestUSD: 9000000}

	// Act
	openInterest, err := parseBitgetOpenInterest(tickers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := parseBitget(rates, openInterest)

	// Assert
	checkOneMarket(t, got, err, want)
}
