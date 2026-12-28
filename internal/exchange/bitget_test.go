package exchange

import "testing"

func TestParseBitget(t *testing.T) {
	// Arrange
	data := []byte(`{"code": "00000", "data": [
		{"symbol": "BTCUSDT", "fundingRate": "-0.00008", "fundingRateInterval": "8"}
	]}`)
	want := Market{Symbol: "BTC", Contract: "BTCUSDT", HourlyRate: -0.00001}

	// Act
	got, err := parseBitget(data)

	// Assert
	checkOneMarket(t, got, err, want)
}

func TestParseBitget_ErrorCode(t *testing.T) {
	// Arrange
	data := []byte(`{"code": "429", "msg": "too many requests"}`)

	// Act
	_, err := parseBitget(data)

	// Assert
	if err == nil {
		t.Error("expected an error, got nil")
	}
}
