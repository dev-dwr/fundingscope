package history

import (
	"context"
	"testing"
	"time"

	"github.com/dev-dwr/fundingscope/internal/store"
)

func TestBuildRows_OnlyCountsSharedDays(t *testing.T) {
	// Arrange: only day 2 has payments on both exchanges.
	totals := []store.DailyTotal{
		{Exchange: "Hyperliquid", Coin: "BTC", Day: 1, Rate: 0.5},
		{Exchange: "Hyperliquid", Coin: "BTC", Day: 2, Rate: 0.25},
		{Exchange: "Binance", Coin: "BTC", Day: 2, Rate: 0.75},
		{Exchange: "Binance", Coin: "BTC", Day: 3, Rate: 1},
	}

	// Act
	rows := buildRows(totals, "Hyperliquid")

	// Assert
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	if rows[0].Hyperliquid != 0.75 || rows[0].Days != 2 {
		t.Errorf("got %+v, want a Hyperliquid total of 0.75 for 2 days", rows[0])
	}
	want := Quote{Rate: 0.75, Gap: 0.5, TypicalGap: 0.5, PositiveDays: 1, Days: 1}
	if got := rows[0].Quotes["Binance"]; got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestBuildRows_IgnoresRoundingErrors(t *testing.T) {
	// Arrange: the rates differ only by a tiny rounding error.
	totals := []store.DailyTotal{
		{Exchange: "Hyperliquid", Coin: "BTC", Day: 1, Rate: 0.25},
		{Exchange: "Binance", Coin: "BTC", Day: 1, Rate: 0.25 + 1e-12},
	}

	// Act
	rows := buildRows(totals, "Hyperliquid")

	// Assert
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	quote := rows[0].Quotes["Binance"]
	if quote.Days != 1 || quote.PositiveDays != 0 {
		t.Errorf("got %+v, want 1 day and no positive days", quote)
	}
}

func TestBuildRows_OneBigDayDoesNotChangeTheTypicalGapMuch(t *testing.T) {
	// Arrange: two normal days and one very big day.
	totals := []store.DailyTotal{
		{Exchange: "Hyperliquid", Coin: "BTC", Day: 1, Rate: 0},
		{Exchange: "Hyperliquid", Coin: "BTC", Day: 2, Rate: 0},
		{Exchange: "Hyperliquid", Coin: "BTC", Day: 3, Rate: 0},
		{Exchange: "Binance", Coin: "BTC", Day: 1, Rate: 0.25},
		{Exchange: "Binance", Coin: "BTC", Day: 2, Rate: 100},
		{Exchange: "Binance", Coin: "BTC", Day: 3, Rate: 0.5},
	}

	// Act
	rows := buildRows(totals, "Hyperliquid")

	// Assert
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	if got := rows[0].Quotes["Binance"].TypicalGap; got != 0.5 {
		t.Errorf("got a typical gap of %v, want 0.5", got)
	}
}

func TestMedian_OddNumberOfDays(t *testing.T) {
	// Arrange
	gaps := []float64{0.75, -0.5, 0.25}

	// Act
	got := median(gaps)

	// Assert
	if got != 0.25 {
		t.Errorf("got %v, want 0.25", got)
	}
}

func TestMedian_EvenNumberOfDays(t *testing.T) {
	// Arrange: the two middle values are 0.25 and 0.75.
	gaps := []float64{0.75, -0.5, 2, 0.25}

	// Act
	got := median(gaps)

	// Assert
	if got != 0.5 {
		t.Errorf("got %v, want 0.5", got)
	}
}

func TestSummary_DoesNotIncludePaymentsAfterTheEnd(t *testing.T) {
	// Arrange: one payment at the end of the week and one just after it.
	ctx := context.Background()
	db := openTestStore(t)
	_, end := timeRange(Week, time.Now())
	err := db.Save(ctx, []store.Payment{
		{Exchange: "Hyperliquid", Coin: "BTC", PaidAt: end, Rate: 0.25},
		{Exchange: "Hyperliquid", Coin: "BTC", PaidAt: end.Add(time.Second), Rate: 0.5},
	})
	if err != nil {
		t.Fatalf("save test payments: %v", err)
	}
	reader := NewReader(db, Source{Name: "Hyperliquid"}, nil)

	// Act
	got, err := reader.Summary(ctx, Week)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.Rows) != 1 || got.Rows[0].Hyperliquid != 0.25 {
		t.Errorf("got %+v, want one row of 0.25", got.Rows)
	}
}
