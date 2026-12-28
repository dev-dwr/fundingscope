// Package swing measures how much the price of a coin moves.
package swing

import (
	"github.com/dev-dwr/fundingscope/internal/exchange"
	"github.com/dev-dwr/fundingscope/internal/funding"
)

// Swing shows how much a price moved. All values are fractions: 0.06 means 6%.
type Swing struct {
	DailySwing float64 `json:"dailySwing"` // median of (high - low) / open
	MaxRise    float64 `json:"maxRise"`    // from a low to a high on a later day
	MaxDrop    float64 `json:"maxDrop"`    // from a high to a low on a later day, zero or negative
}

// Calculate returns the swing of daily candles, oldest first. It needs at
// least one candle.
func Calculate(candles []exchange.Candle) Swing {
	var result Swing
	var ranges []float64
	lowest, highest := candles[0].Low, candles[0].High

	for i, c := range candles {
		ranges = append(ranges, (c.High-c.Low)/c.Open)

		// lowest and highest are from earlier days. Inside one day, we don't
		// know if the low or the high came first.
		if i > 0 {
			result.MaxRise = max(result.MaxRise, c.High/lowest-1)
			result.MaxDrop = min(result.MaxDrop, c.Low/highest-1)
		}
		lowest = min(lowest, c.Low)
		highest = max(highest, c.High)
	}

	result.DailySwing = funding.Median(ranges)
	return result
}
