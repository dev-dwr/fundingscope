package collector

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/dev-dwr/fundingscope/internal/exchange"
	"github.com/dev-dwr/fundingscope/internal/match"
	"github.com/dev-dwr/fundingscope/internal/swing"
)

func TestCache_Refresh(t *testing.T) {
	// Arrange: simple numbers, so the gap is exact.
	hyperliquid := btcSource("Hyperliquid", 0.25)
	binance := btcSource("Binance", 0.75)
	cache := NewCache(hyperliquid, []Source{binance}, swing.NewLoader(), match.NewChecker())
	want := Quote{Rate: 0.75, Gap: 0.5, MarkPrice: 90000}

	// Act
	err := cache.Refresh(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	rows := cache.Snapshot().Rows
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	if got := rows[0].Quotes["Binance"]; got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestCache_KeepsOldRatesWhenHyperliquidFails(t *testing.T) {
	// Arrange: the first load works, then Hyperliquid goes down.
	cache := NewCache(btcSource("Hyperliquid", 0.25), nil, swing.NewLoader(), match.NewChecker())
	if err := cache.Refresh(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cache.hyperliquid.Fetch = func(context.Context) ([]exchange.Market, error) {
		return nil, errors.New("server is down")
	}

	// Act
	err := cache.Refresh(context.Background())

	// Assert
	if err == nil {
		t.Error("expected an error, got nil")
	}
	if got := len(cache.Snapshot().Rows); got != 1 {
		t.Errorf("got %d rows, want the 1 old row", got)
	}
}

func TestCache_LeavesOutPricesWhenHyperliquidFails(t *testing.T) {
	// Arrange: the first load works, then Hyperliquid goes down.
	binance := Source{Name: "Binance", Fetch: func(context.Context) ([]exchange.Market, error) {
		return []exchange.Market{{Symbol: "BTC", HourlyRate: 0.75, MarkPrice: 90000, OpenInterestUSD: 9000000}}, nil
	}}
	cache := NewCache(btcSource("Hyperliquid", 0.25), []Source{binance}, swing.NewLoader(), match.NewChecker())
	if err := cache.Refresh(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	before := cache.Snapshot()
	cache.hyperliquid.Fetch = func(context.Context) ([]exchange.Market, error) {
		return nil, errors.New("server is down")
	}
	want := Quote{Rate: 0.75, Gap: 0.5, OpenInterestUSD: 9000000}

	// Act
	_ = cache.Refresh(context.Background()) // another test checks the error

	// Assert: only the prices are gone.
	row := cache.Snapshot().Rows[0]
	if row.MarkPrice != 0 || row.Hyperliquid != 0.25 {
		t.Errorf("got %+v, want the old rate without a price", row)
	}
	if got := row.Quotes["Binance"]; got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if before.Rows[0].MarkPrice != 90000 || before.Rows[0].Quotes["Binance"].MarkPrice != 90000 {
		t.Error("a snapshot that someone is reading must not change")
	}
}

func TestCache_LeavesOutOnlyTheOldPrice(t *testing.T) {
	// Arrange: the stocks and commodities could not be updated.
	hyperliquid := Source{Name: "Hyperliquid", Fetch: func(context.Context) ([]exchange.Market, error) {
		return []exchange.Market{
			{Symbol: "xyz:GOLD", HourlyRate: 0.25, MarkPrice: 3600, PriceIsOld: true, OpenInterestUSD: 36000},
			{Symbol: "xyz:NVDA", HourlyRate: 0.25, MarkPrice: 100, PriceIsOld: true},
		}, nil
	}}
	gate := Source{Name: "Gate", Fetch: func(context.Context) ([]exchange.Market, error) {
		return []exchange.Market{
			{Symbol: "xyz:GOLD", HourlyRate: 0.75, MarkPrice: 3610},
			{Symbol: "xyz:NVDA", HourlyRate: 0.75, MarkPrice: 900},
		}, nil
	}}
	cache := NewCache(hyperliquid, []Source{gate}, swing.NewLoader(), match.NewChecker())

	// Act
	err := cache.Refresh(context.Background())

	// Assert: the old price is still used to find the wrong NVDA.
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	rows := cache.Snapshot().Rows
	if gold := rows[0]; gold.MarkPrice != 0 || gold.Hyperliquid != 0.25 || gold.OpenInterestUSD != 36000 {
		t.Errorf("got %+v, want everything except the price", gold)
	}
	if got := rows[0].Quotes["Gate"].MarkPrice; got != 3610 {
		t.Errorf("got Gate price %v, want 3610", got)
	}
	if got, found := rows[1].Quotes["Gate"]; found {
		t.Errorf("got %+v, want no NVDA quote", got)
	}
}

func TestCache_PassesOnOpenInterest(t *testing.T) {
	// Arrange
	binance := Source{Name: "Binance", Fetch: func(context.Context) ([]exchange.Market, error) {
		return []exchange.Market{{Symbol: "BTC", HourlyRate: 0.75, MarkPrice: 90000, OpenInterestUSD: 9000000}}, nil
	}}
	cache := NewCache(btcSource("Hyperliquid", 0.25), []Source{binance}, swing.NewLoader(), match.NewChecker())
	want := Quote{Rate: 0.75, Gap: 0.5, MarkPrice: 90000, OpenInterestUSD: 9000000}

	// Act
	err := cache.Refresh(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := cache.Snapshot().Rows[0].Quotes["Binance"]; got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestQuote_LeavesOutUnknownValues(t *testing.T) {
	// Arrange
	quote := Quote{Rate: 0.75, Gap: 0.5}
	want := `{"rate":0.75,"gap":0.5}`

	// Act
	got, err := json.Marshal(quote)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestRow_PriceSwing(t *testing.T) {
	tests := []struct {
		name  string
		swing *swing.Swing
		want  string
	}{
		{
			name:  "known, and zero is a real value",
			swing: &swing.Swing{DailySwing: 0.06, MaxRise: 0, MaxDrop: -0.28},
			want:  `{"coin":"BTC","openInterestUsd":0,"hyperliquid":0,"quotes":null,"dailySwing":0.06,"maxRise":0,"maxDrop":-0.28}`,
		},
		{
			name:  "unknown is left out",
			swing: nil,
			want:  `{"coin":"BTC","openInterestUsd":0,"hyperliquid":0,"quotes":null}`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Arrange
			row := Row{Coin: "BTC", Swing: test.swing}

			// Act
			got, err := json.Marshal(row)

			// Assert
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if string(got) != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}

func TestCache_LeavesOutWrongMatches(t *testing.T) {
	// Arrange: PURR is a coin on Hyperliquid and a stock on Bybit. PEPE is the
	// same coin on both, but in different units.
	markets := func(list ...exchange.Market) func(context.Context) ([]exchange.Market, error) {
		return func(context.Context) ([]exchange.Market, error) { return list, nil }
	}
	hyperliquid := Source{Name: "Hyperliquid", Fetch: markets(
		exchange.Market{Symbol: "PEPE", Contract: "kPEPE", MarkPrice: 0.0000035},
		exchange.Market{Symbol: "PURR", Contract: "PURR", MarkPrice: 0.05},
	)}
	bybit := Source{Name: "Bybit", Fetch: markets(
		exchange.Market{Symbol: "PEPE", Contract: "1000PEPEUSDT", MarkPrice: 0.0000035},
		exchange.Market{Symbol: "PURR", Contract: "PURRUSDT", MarkPrice: 6, OpenInterestUSD: 9000000},
	)}
	cache := NewCache(hyperliquid, []Source{bybit}, swing.NewLoader(), match.NewChecker())

	// Act
	err := cache.Refresh(context.Background())

	// Assert: a missing quote has no rate and no open interest.
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	rows := cache.Snapshot().Rows
	if _, found := rows[0].Quotes["Bybit"]; !found {
		t.Error("PEPE must stay")
	}
	if got, found := rows[1].Quotes["Bybit"]; found {
		t.Errorf("got %+v, want no PURR quote", got)
	}
}

// btcSource is a fake exchange that has only BTC.
func btcSource(name string, rate float64) Source {
	return Source{Name: name, Fetch: func(context.Context) ([]exchange.Market, error) {
		return []exchange.Market{{Symbol: "BTC", HourlyRate: rate, MarkPrice: 90000}}, nil
	}}
}
