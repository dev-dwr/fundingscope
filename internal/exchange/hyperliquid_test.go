package exchange

import (
	"testing"
	"time"
)

func TestParseHyperliquid(t *testing.T) {
	// Arrange
	data := []byte(`[
		{"universe": [{"name": "BTC"}]},
		[{"funding": "0.0000125", "openInterest": "100", "markPx": "90000"}]
	]`)
	want := Market{Symbol: "BTC", Contract: "BTC", HourlyRate: 0.0000125, MarkPrice: 90000, OpenInterestUSD: 9000000}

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

func TestParseHyperliquid_NoPrice(t *testing.T) {
	// Arrange
	data := []byte(`[{"universe": [{"name": "BTC"}]}, [{"funding": "0.25", "openInterest": "100", "markPx": null}]]`)
	want := Market{Symbol: "BTC", Contract: "BTC", HourlyRate: 0.25}

	// Act
	got, err := parseHyperliquid(data)

	// Assert
	checkOneMarket(t, got, err, want)
}

func TestParseHyperliquidCandles(t *testing.T) {
	// Arrange
	data := []byte(`[{"t": 1795824000000, "s": "kPEPE", "i": "1d", "o": "0.0035", "c": "0.0034", "h": "0.0036", "l": "0.0033"}]`)
	want := Candle{
		Day:  time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC),
		Open: 0.0035,
		High: 0.0036,
		Low:  0.0033,
	}

	// Act
	got, err := parseHyperliquidCandles(data)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %+v, want only %+v", got, want)
	}
}

func TestParseHyperliquidCandles_RejectsZeroPrice(t *testing.T) {
	// Arrange
	data := []byte(`[{"o": "0", "h": "0.0036", "l": "0.0033"}]`)

	// Act
	_, err := parseHyperliquidCandles(data)

	// Assert
	if err == nil {
		t.Error("expected an error, got nil")
	}
}
