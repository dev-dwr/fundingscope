package exchange

import "testing"

func TestParseBinance_DefaultInterval(t *testing.T) {
	// Arrange
	rates := []byte(`[{"symbol": "BTCUSDT", "lastFundingRate": "0.00008"}]`)
	intervals := []byte(`[]`)
	want := Market{Symbol: "BTC", Contract: "BTCUSDT", HourlyRate: 0.00001}

	// Act
	got, err := parseBinance(rates, intervals)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseBinance_CustomInterval(t *testing.T) {
	// Arrange
	rates := []byte(`[{"symbol": "1000PEPEUSDT", "lastFundingRate": "0.00008"}]`)
	intervals := []byte(`[{"symbol": "1000PEPEUSDT", "fundingIntervalHours": 4}]`)
	want := Market{Symbol: "PEPE", Contract: "1000PEPEUSDT", HourlyRate: 0.00002}

	// Act
	got, err := parseBinance(rates, intervals)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseBinance_SkipsDatedContracts(t *testing.T) {
	// Arrange
	rates := []byte(`[{"symbol": "BTCUSDT_270326", "lastFundingRate": ""}]`)
	intervals := []byte(`[]`)

	// Act
	got, err := parseBinance(rates, intervals)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %+v, want no markets", got)
	}
}
