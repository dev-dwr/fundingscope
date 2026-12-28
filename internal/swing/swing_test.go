package swing

import (
	"math"
	"testing"

	"github.com/dev-dwr/fundingscope/internal/exchange"
)

func TestCalculate_UsesTheOrderOfDays(t *testing.T) {
	tests := []struct {
		name     string
		candles  []exchange.Candle
		wantRise float64
		wantDrop float64
	}{
		{
			name: "price goes up",
			candles: []exchange.Candle{
				{Open: 100, High: 110, Low: 100},
				{Open: 140, High: 150, Low: 140},
			},
			wantRise: 0.5, // 100 to 150
			wantDrop: 0,   // no later day is below 110
		},
		{
			name: "price goes down",
			candles: []exchange.Candle{
				{Open: 200, High: 200, Low: 180},
				{Open: 110, High: 120, Low: 100},
			},
			wantRise: 0,    // no later day is above 180
			wantDrop: -0.5, // 200 to 100
		},
		{
			name: "one day alone has no later day",
			candles: []exchange.Candle{
				{Open: 100, High: 200, Low: 50},
			},
			wantRise: 0,
			wantDrop: 0,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Arrange: the candles are in the table above.

			// Act
			got := Calculate(test.candles)

			// Assert
			if !isClose(got.MaxRise, test.wantRise) {
				t.Errorf("got rise %v, want %v", got.MaxRise, test.wantRise)
			}
			if !isClose(got.MaxDrop, test.wantDrop) {
				t.Errorf("got drop %v, want %v", got.MaxDrop, test.wantDrop)
			}
		})
	}
}

func TestCalculate_OneWildDayDoesNotChangeTheMedianMuch(t *testing.T) {
	// Arrange: calm days move between 4% and 6%, the wild day moves 100%.
	candles := []exchange.Candle{
		{Open: 100, High: 104, Low: 100},
		{Open: 100, High: 105, Low: 100},
		{Open: 100, High: 180, Low: 80},
		{Open: 100, High: 105, Low: 100},
		{Open: 100, High: 106, Low: 100},
	}

	// Act
	got := Calculate(candles)

	// Assert
	if !isClose(got.DailySwing, 0.05) {
		t.Errorf("got daily swing %v, want 0.05", got.DailySwing)
	}
}

func isClose(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}
