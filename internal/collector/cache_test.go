package collector

import (
	"context"
	"errors"
	"testing"

	"github.com/dev-dwr/fundingscope/internal/exchange"
)

func TestCache_Refresh(t *testing.T) {
	// Arrange: simple numbers, so the gap is exact.
	hyperliquid := btcSource("Hyperliquid", 0.25)
	binance := btcSource("Binance", 0.75)
	cache := NewCache(hyperliquid, []Source{binance})
	want := Quote{Rate: 0.75, Gap: 0.5}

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
	cache := NewCache(btcSource("Hyperliquid", 0.25), nil)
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

// btcSource is a fake exchange that has only BTC.
func btcSource(name string, rate float64) Source {
	return Source{Name: name, Fetch: func(context.Context) ([]exchange.Market, error) {
		return []exchange.Market{{Symbol: "BTC", HourlyRate: rate}}, nil
	}}
}
