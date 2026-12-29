package swing

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/dev-dwr/fundingscope/internal/exchange"
)

func TestRefresh_LoadsTheLast30FullDays(t *testing.T) {
	// Arrange
	loader := NewLoader()
	var from, to time.Time
	load := func(_ context.Context, _ string, start, end time.Time) ([]exchange.Candle, error) {
		from, to = start, end
		return calmDays(30), nil
	}

	// Act
	loader.refresh(context.Background(), []string{"kPEPE"}, 0, load)

	// Assert
	if loader.Get("kPEPE") == nil {
		t.Error("got no swing for kPEPE")
	}
	if to.After(time.Now()) || !to.Equal(to.Truncate(24*time.Hour)) {
		t.Errorf("got end %v, want the last midnight in UTC", to)
	}
	if got := to.Sub(from); got != 30*24*time.Hour {
		t.Errorf("got %v, want 30 days", got)
	}
}

func TestRefresh_KeepsOldValueAfterError(t *testing.T) {
	// Arrange: BTC has a value, then its next call fails.
	loader := NewLoader()
	loader.save("BTC", Swing{DailySwing: 0.05})
	load := func(_ context.Context, contract string, _, _ time.Time) ([]exchange.Candle, error) {
		if contract == "BTC" {
			return nil, errors.New("server is down")
		}
		return calmDays(30), nil
	}

	// Act
	loader.refresh(context.Background(), []string{"BTC", "ETH"}, 0, load)

	// Assert
	if got := loader.Get("BTC"); got == nil || got.DailySwing != 0.05 {
		t.Errorf("got %+v, want the old value of BTC", got)
	}
	if loader.Get("ETH") == nil {
		t.Error("got no swing for ETH, want it to load after the error")
	}
}

func TestRefresh_LeavesOutNewCoins(t *testing.T) {
	// Arrange
	loader := NewLoader()
	load := func(context.Context, string, time.Time, time.Time) ([]exchange.Candle, error) {
		return calmDays(29), nil
	}

	// Act
	loader.refresh(context.Background(), []string{"NEW"}, 0, load)

	// Assert
	if got := loader.Get("NEW"); got != nil {
		t.Errorf("got %+v, want nothing", got)
	}
}

func TestLoadOrder(t *testing.T) {
	// Arrange
	markets := []exchange.Market{
		{Symbol: "PEPE", Contract: "kPEPE", OpenInterestUSD: 10},
		{Symbol: "BTC", Contract: "BTC", OpenInterestUSD: 100},
		{Symbol: "xyz:CL", Contract: "xyz:CL", OpenInterestUSD: 1},
		{Symbol: "xyz:GOLD", Contract: "xyz:GOLD", OpenInterestUSD: 5},
	}
	want := []string{"xyz:GOLD", "xyz:CL", "BTC", "kPEPE"}

	// Act
	got := loadOrder(markets)

	// Assert
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func calmDays(count int) []exchange.Candle {
	return slices.Repeat([]exchange.Candle{{Open: 100, High: 105, Low: 100}}, count)
}
