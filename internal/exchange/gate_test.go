package exchange

import "testing"

func TestParseGate(t *testing.T) {
	// Arrange: 28800 seconds are 8 hours.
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
