package exchange

import "testing"

func TestParseHyperliquid(t *testing.T) {
	// Arrange
	data := []byte(`[
		{"universe": [{"name": "BTC"}]},
		[{"funding": "0.0000125", "openInterest": "100", "markPx": "90000"}]
	]`)
	want := Market{Symbol: "BTC", Contract: "BTC", HourlyRate: 0.0000125, OpenInterestUSD: 9000000}

	// Act
	got, err := parseHyperliquid(data)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d markets, want 1", len(got))
	}
	if got[0] != want {
		t.Errorf("got %+v, want %+v", got[0], want)
	}
}

func TestParseHyperliquid_SkipsDelisted(t *testing.T) {
	// Arrange
	data := []byte(`[
		{"universe": [{"name": "MATIC", "isDelisted": true}, {"name": "BTC"}]},
		[
			{"funding": "0", "openInterest": "0", "markPx": "0.3"},
			{"funding": "0.0000125", "openInterest": "100", "markPx": "90000"}
		]
	]`)

	// Act
	got, err := parseHyperliquid(data)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].Symbol != "BTC" {
		t.Errorf("got %+v, want only BTC", got)
	}
}
