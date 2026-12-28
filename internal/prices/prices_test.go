package prices

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dev-dwr/fundingscope/internal/exchange"
	"github.com/dev-dwr/fundingscope/internal/history"
)

// fakeCandles returns two days and remembers how it was called.
type fakeCandles struct {
	calls    int
	from, to time.Time
	err      error
}

func (f *fakeCandles) load(_ context.Context, _ string, from, to time.Time) ([]exchange.Candle, error) {
	f.calls++
	f.from, f.to = from, to
	if f.err != nil {
		return nil, f.err
	}
	return []exchange.Candle{
		{Day: from, Open: 100, High: 110, Low: 95},
		{Day: from.AddDate(0, 0, 1), Open: 105, High: 120, Low: 90},
	}, nil
}

func TestPrices_UsesTheDaysOfTheHistory(t *testing.T) {
	// Arrange
	now := time.Date(2026, 12, 28, 17, 0, 0, 0, time.UTC)
	candles := &fakeCandles{}
	reader := NewReader(candles.load)
	reader.now = func() time.Time { return now }
	wantFrom, wantTo := history.TimeRange(history.Week, now)

	// Act
	got, err := reader.Prices(context.Background(), "ENA", history.Week)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !candles.from.Equal(wantFrom) || !candles.to.Equal(wantTo) {
		t.Errorf("loaded %v to %v, want %v to %v", candles.from, candles.to, wantFrom, wantTo)
	}
	if !got.From.Equal(wantFrom) || !got.To.Equal(wantTo) {
		t.Errorf("got %v to %v, want %v to %v", got.From, got.To, wantFrom, wantTo)
	}
	if got.StartPrice != 100 {
		t.Errorf("got start price %v, want 100, the first open", got.StartPrice)
	}
	want := Day{Date: "2026-12-22", High: 120, Low: 90}
	if len(got.Days) != 2 || got.Days[1] != want {
		t.Errorf("got %+v, want 2 days and the last one %+v", got.Days, want)
	}
}

func TestPrices_StayInMemoryForOneHour(t *testing.T) {
	start := time.Date(2026, 12, 28, 17, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		start     time.Time
		wait      time.Duration
		wantCalls int
	}{
		{"59 minutes later", start, 59 * time.Minute, 1},
		{"1 hour later", start, time.Hour, 2},
		// The history moves to the next day at 02:00.
		{"a new day started", time.Date(2026, 12, 28, 1, 55, 0, 0, time.UTC), 10 * time.Minute, 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Arrange: the prices were loaded once.
			now := test.start
			candles := &fakeCandles{}
			reader := NewReader(candles.load)
			reader.now = func() time.Time { return now }
			if _, err := reader.Prices(context.Background(), "ENA", history.Month); err != nil {
				t.Fatalf("first load: %v", err)
			}
			now = now.Add(test.wait)

			// Act
			_, err := reader.Prices(context.Background(), "ENA", history.Month)

			// Assert
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if candles.calls != test.wantCalls {
				t.Errorf("got %d calls, want %d", candles.calls, test.wantCalls)
			}
		})
	}
}

func TestPrices_KeepsCoinsAndPeriodsApart(t *testing.T) {
	// Arrange
	candles := &fakeCandles{}
	reader := NewReader(candles.load)
	ctx := context.Background()

	// Act
	_, err1 := reader.Prices(ctx, "ENA", history.Week)
	_, err2 := reader.Prices(ctx, "ENA", history.Month)
	_, err3 := reader.Prices(ctx, "BTC", history.Week)

	// Assert
	if err := errors.Join(err1, err2, err3); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if candles.calls != 3 {
		t.Errorf("got %d calls, want 3", candles.calls)
	}
}

func TestPrices_TriesAgainAfterAnError(t *testing.T) {
	// Arrange: the first call fails.
	candles := &fakeCandles{err: errors.New("server is down")}
	reader := NewReader(candles.load)
	_, firstErr := reader.Prices(context.Background(), "ENA", history.Week)
	candles.err = nil

	// Act
	_, err := reader.Prices(context.Background(), "ENA", history.Week)

	// Assert
	if firstErr == nil {
		t.Error("expected an error from the first call, got nil")
	}
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestPrices_NoDaysIsAnError(t *testing.T) {
	// Arrange
	load := func(context.Context, string, time.Time, time.Time) ([]exchange.Candle, error) {
		return nil, nil
	}

	// Act
	_, err := NewReader(load).Prices(context.Background(), "NEW", history.Week)

	// Assert
	if err == nil {
		t.Error("expected an error, got nil")
	}
}
