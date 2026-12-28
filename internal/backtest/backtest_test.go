package backtest

import (
	"testing"

	"github.com/dev-dwr/fundingscope/internal/store"
)

var btc = Pair{Coin: "BTC", Exchange: "Binance"}

func TestRun_DirectionComesOnlyFromTheFirstHalf(t *testing.T) {
	// Arrange: the gap is below zero at first, then far above zero.
	totals := btcTotals(-0.5, -0.5, 4, 4)

	// Act
	results := Run(totals, "Hyperliquid", 1, 4, map[Pair]bool{btc: true}, 0)

	// Assert: short Hyperliquid is kept, so the second half loses.
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	got := results[0]
	if got.LongHyperliquid || got.FirstHalf != 1 || got.SecondHalf != -8 {
		t.Errorf("got %+v, want short Hyperliquid, 1 and then -8", got)
	}
}

func TestRun_PaysTheCostOnce(t *testing.T) {
	// Arrange
	totals := btcTotals(1, 1, 1, 1, 1, 1)

	// Act
	results := Run(totals, "Hyperliquid", 1, 6, map[Pair]bool{btc: true}, 0.5)

	// Assert: 3 days of 1, minus one cost of 0.5.
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if results[0].SecondHalf != 2.5 {
		t.Errorf("got %v, want 2.5", results[0].SecondHalf)
	}
}

// btcTotals returns totals with these daily gaps, starting on day 1.
func btcTotals(gaps ...float64) []store.DailyTotal {
	var totals []store.DailyTotal
	for i, gap := range gaps {
		day := int64(i + 1)
		totals = append(totals,
			store.DailyTotal{Exchange: "Hyperliquid", Coin: "BTC", Day: day, Rate: 0.25},
			store.DailyTotal{Exchange: "Binance", Coin: "BTC", Day: day, Rate: 0.25 + gap})
	}
	return totals
}
