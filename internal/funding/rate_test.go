package funding

import (
	"math"
	"testing"
)

func TestHourlyRate(t *testing.T) {
	// Arrange
	rate := 0.0080
	intervalHours := 8
	want := 0.0010

	// Act
	got, err := HourlyRate(rate, intervalHours)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !almostEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestHourlyRate_ZeroInterval(t *testing.T) {
	// Arrange
	rate := 0.0080
	intervalHours := 0

	// Act
	_, err := HourlyRate(rate, intervalHours)

	// Assert
	if err == nil {
		t.Error("expected an error, got nil")
	}
}

func TestGap(t *testing.T) {
	// Arrange
	binance := 0.0010
	hyperliquid := 0.0013
	want := -0.0003

	// Act
	got := Gap(binance, hyperliquid)

	// Assert
	if !almostEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-12
}
