package history

import (
	"testing"
	"time"
)

func TestTimeRange_EightHoursSkipsBlockThatJustEnded(t *testing.T) {
	// Arrange: the block that ended at 16:00 is only 1 hour old.
	now := time.Date(2026, 12, 28, 17, 0, 0, 0, time.UTC)

	// Act
	from, to := timeRange(EightHours, now)

	// Assert
	wantFrom := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	wantTo := time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC)
	if !from.Equal(wantFrom) || !to.Equal(wantTo) {
		t.Errorf("got %v to %v, want %v to %v", from, to, wantFrom, wantTo)
	}
}

func TestTimeRange_EightHoursUsesLastBlock(t *testing.T) {
	// Arrange: the block that ended at 16:00 is more than 2 hours old.
	now := time.Date(2026, 12, 28, 18, 30, 0, 0, time.UTC)

	// Act
	from, to := timeRange(EightHours, now)

	// Assert
	wantFrom := time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC)
	wantTo := time.Date(2026, 12, 28, 16, 0, 0, 0, time.UTC)
	if !from.Equal(wantFrom) || !to.Equal(wantTo) {
		t.Errorf("got %v to %v, want %v to %v", from, to, wantFrom, wantTo)
	}
}

func TestTimeRange_WeekSkipsYesterdayAtFirst(t *testing.T) {
	// Arrange: yesterday ended only 1 hour ago.
	now := time.Date(2026, 12, 28, 1, 0, 0, 0, time.UTC)

	// Act
	from, to := timeRange(Week, now)

	// Assert
	wantFrom := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	wantTo := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	if !from.Equal(wantFrom) || !to.Equal(wantTo) {
		t.Errorf("got %v to %v, want %v to %v", from, to, wantFrom, wantTo)
	}
}
