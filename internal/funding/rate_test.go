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

func TestMedian_OddNumberOfDays(t *testing.T) {
	// Arrange
	gaps := []float64{0.75, -0.5, 0.25}

	// Act
	got := Median(gaps)

	// Assert
	if got != 0.25 {
		t.Errorf("got %v, want 0.25", got)
	}
}

func TestMedian_EvenNumberOfDays(t *testing.T) {
	// Arrange: the two middle values are 0.25 and 0.75.
	gaps := []float64{0.75, -0.5, 2, 0.25}

	// Act
	got := Median(gaps)

	// Assert
	if got != 0.5 {
		t.Errorf("got %v, want 0.5", got)
	}
}

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-12
}
