// Package backtest tests if funding gaps keep their direction: it opens one
// long and one short, and leaves them.
package backtest

import (
	"cmp"
	"slices"
	"time"

	"github.com/dev-dwr/fundingscope/internal/funding"
	"github.com/dev-dwr/fundingscope/internal/store"
)

const (
	// saveTime is how long ago a day must have ended, so that its payments
	// had time to be saved. The page uses the same time.
	saveTime = 2 * time.Hour

	// minGap keeps rounding errors from counting as a day with a profit.
	minGap = 1e-9
)

// Pair is one coin on one exchange, compared with Hyperliquid.
type Pair struct {
	Coin     string
	Exchange string
}

// Result is one trade. Results are fractions of the size of one side.
type Result struct {
	Pair
	LongHyperliquid bool    // if false, short Hyperliquid and long the exchange
	FirstHalf       float64 // before costs
	SecondHalf      float64 // after costs
	ProfitDays      int     // in the second half, before costs
	Days            int     // in the second half
}

// FullDays returns the first and last full UTC day, as days since 1970.
// firstPaidAt is the first saved Hyperliquid payment. Hyperliquid pays every
// hour, so a day is full only if it starts with the payment at 01:00.
func FullDays(firstPaidAt, now time.Time) (first, last int64) {
	hour := firstPaidAt.Unix() / 3600
	first = (hour + 22) / 24 // hour 1 is still day 0, hour 2 gives day 1
	last = now.Add(-saveTime).Unix()/86400 - 1
	return first, last
}

// Run picks the direction of each allowed pair in the first half of the days
// and holds it for the second half. It returns the best pair of each coin,
// the highest first half first. Pairs with missing days are skipped.
func Run(totals []store.DailyTotal, hyperliquid string, first, last int64, allowed map[Pair]bool, cost float64) []Result {
	middle := first + (last-first+1)/2 // first day of the second half

	var results []Result
	for pair, gaps := range findGaps(totals, hyperliquid, first, last) {
		if !allowed[pair] || int64(len(gaps)) != last-first+1 {
			continue
		}
		total := 0.0
		for day := first; day < middle; day++ {
			total += gaps[day]
		}
		if total == 0 {
			continue // no direction
		}
		side := 1.0
		if total < 0 {
			side = -1
		}

		result := Result{
			Pair:            pair,
			LongHyperliquid: total > 0,
			FirstHalf:       side * total,
			SecondHalf:      -cost,
			Days:            int(last - middle + 1),
		}
		for day := middle; day <= last; day++ {
			earned := side * gaps[day]
			result.SecondHalf += earned
			if earned > minGap {
				result.ProfitDays++
			}
		}
		results = append(results, result)
	}

	// The names decide between equal pairs, so every run gives the same result.
	slices.SortFunc(results, func(a, b Result) int {
		return cmp.Or(
			cmp.Compare(b.FirstHalf, a.FirstHalf),
			cmp.Compare(a.Coin, b.Coin),
			cmp.Compare(a.Exchange, b.Exchange),
		)
	})
	seen := make(map[string]bool)
	return slices.DeleteFunc(results, func(r Result) bool {
		again := seen[r.Coin]
		seen[r.Coin] = true
		return again
	})
}

// findGaps returns the gap of each day that both exchanges have.
func findGaps(totals []store.DailyTotal, hyperliquid string, first, last int64) map[Pair]map[int64]float64 {
	type coinDay struct {
		coin string
		day  int64
	}
	hyperliquidRates := make(map[coinDay]float64)
	for _, total := range totals {
		if total.Exchange == hyperliquid {
			hyperliquidRates[coinDay{total.Coin, total.Day}] = total.Rate
		}
	}

	gaps := make(map[Pair]map[int64]float64)
	for _, total := range totals {
		rate, ok := hyperliquidRates[coinDay{total.Coin, total.Day}]
		if !ok || total.Exchange == hyperliquid || total.Day < first || total.Day > last {
			continue
		}
		pair := Pair{Coin: total.Coin, Exchange: total.Exchange}
		if gaps[pair] == nil {
			gaps[pair] = make(map[int64]float64)
		}
		gaps[pair][total.Day] = funding.Gap(total.Rate, rate)
	}
	return gaps
}
