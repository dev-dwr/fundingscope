package funding

import "fmt"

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
