package history

import "time"

// Period is a length of time that we can add up payments for.
type Period string

// The periods that the page can show.
const (
	EightHours  Period = "8h"
	Day         Period = "day"
	Week        Period = "week"
	Month       Period = "month"
	ThreeMonths Period = "3months"
)

// saveTime is how long we wait before we use a block or day that just ended.
// New payments are loaded once an hour, and loading all coins takes a while.
// Without the wait, the newest payments would be missing from the totals.
const saveTime = 2 * time.Hour

const day = 24 * time.Hour

var periodLengths = map[Period]time.Duration{
	EightHours:  8 * time.Hour,
	Day:         day,
	Week:        7 * day,
	Month:       30 * day,
	ThreeMonths: 90 * day,
}

// Valid reports whether p is one of the known periods.
func (p Period) Valid() bool {
	_, ok := periodLengths[p]
	return ok
}

// timeRange returns the start and end of a valid period. It ends with the
// last full UTC day, or for 8h with the last full block of 8 hours, that
// ended at least saveTime before now.
func timeRange(period Period, now time.Time) (from, to time.Time) {
	block := day
	if period == EightHours {
		block = 8 * time.Hour
	}
	to = now.UTC().Add(-saveTime).Truncate(block)
	return to.Add(-periodLengths[period]), to
}
