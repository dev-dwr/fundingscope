package funding

import (
	"fmt"
	"slices"
)

// HourlyRate converts a funding rate to a one hour rate.
func HourlyRate(rate float64, intervalHours int) (float64, error) {
	if intervalHours <= 0 {
		return 0, fmt.Errorf("invalid funding interval: %d hours", intervalHours)
	}
	return rate / float64(intervalHours), nil
}

// Gap returns how much higher the other rate is than Hyperliquid's.
func Gap(other, hyperliquid float64) float64 {
	return other - hyperliquid
}

// Median returns the middle value, or the average of the two middle values
// when the number of values is even. It needs at least one value.
func Median(values []float64) float64 {
	sorted := slices.Sorted(slices.Values(values))
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return (sorted[middle-1] + sorted[middle]) / 2
}
