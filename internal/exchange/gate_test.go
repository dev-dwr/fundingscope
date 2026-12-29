package exchange

import "testing"

func TestParseGate(t *testing.T) {
	// Arrange: 28800 seconds are 8 hours. The open interest is missing.
	data := []byte(`[
		{"name": "BTC_USDT", "funding_rate": "0.00008", "funding_interval": 28800},
		{"name": "OLD_USDT", "funding_rate": "0.00008", "funding_interval": 28800, "in_delisting": true}
	]`)
	want := Market{Symbol: "BTC", Contract: "BTC_USDT", HourlyRate: 0.00001}

	// Act
	got, err := parseGate(data)

	// Assert
	checkOneMarket(t, got, err, want)
}

func TestParseGate_OpenInterest(t *testing.T) {
	// Arrange: 200 contracts of 0.5 coins at 90000 dollars.
	data := []byte(`[
		{"name": "BTC_USDT", "funding_rate": "0.00008", "funding_interval": 28800,
			"position_size": 200, "quanto_multiplier": "0.5", "mark_price": "90000"}
	]`)
	want := Market{Symbol: "BTC", Contract: "BTC_USDT", HourlyRate: 0.00001, MarkPrice: 90000, OpenInterestUSD: 9000000}

	// Act
	got, err := parseGate(data)

	// Assert
	checkOneMarket(t, got, err, want)
}
