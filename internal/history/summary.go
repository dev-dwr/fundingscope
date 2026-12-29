package history

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/dev-dwr/fundingscope/internal/funding"
	"github.com/dev-dwr/fundingscope/internal/match"
	"github.com/dev-dwr/fundingscope/internal/store"
)

const (
	// summaryAge is how long a summary stays in memory.
	summaryAge = 5 * time.Minute

	// minGap keeps rounding errors from counting as a positive or negative gap.
	minGap = 1e-9
)

// Quote compares one exchange with Hyperliquid. It covers only the days when
// both have payments.
type Quote struct {
	Rate         float64 `json:"rate"`
	Gap          float64 `json:"gap"`        // Rate minus Hyperliquid's rate
	TypicalGap   float64 `json:"typicalGap"` // median of the daily gaps
	PositiveDays int     `json:"positiveDays"`
	NegativeDays int     `json:"negativeDays"` // days with no gap are in neither count
	Days         int     `json:"days"`
}

// Row is the paid funding for one coin. Its Hyperliquid total can cover more
// days than a quote, because a quote covers only shared days.
type Row struct {
	Coin        string           `json:"coin"`
	Hyperliquid float64          `json:"hyperliquid"`
	Days        int              `json:"days"`
	Quotes      map[string]Quote `json:"quotes"` // key is the exchange name
}

// Summary is the paid funding for all coins in one period.
type Summary struct {
	Period    Period    `json:"period"`
	From      time.Time `json:"from"`
	To        time.Time `json:"to"`
	Exchanges []string  `json:"exchanges"`
	Rows      []Row     `json:"rows"`

	// PricesChecked is false while an exchange is left out because its prices
	// were not compared yet. The page then asks again soon.
	PricesChecked bool `json:"pricesChecked"`
}

type savedSummary struct {
	summary  Summary
	loadedAt time.Time
	version  int // of the price check
}

// Reader makes summaries from the payments database.
type Reader struct {
	store       *store.Store
	hyperliquid string
	exchanges   []string
	matches     *match.Checker

	mu    sync.Mutex
	saved map[Period]savedSummary
}

// NewReader creates a Reader that compares the others with Hyperliquid.
// Saved payments of wrong matches are ignored.
func NewReader(db *store.Store, hyperliquid Source, others []Source, matches *match.Checker) *Reader {
	exchanges := []string{}
	for _, source := range others {
		exchanges = append(exchanges, source.Name)
	}
	return &Reader{
		store:       db,
		hyperliquid: hyperliquid.Name,
		exchanges:   exchanges,
		matches:     matches,
		saved:       make(map[Period]savedSummary),
	}
}

// Summary returns the funding paid in a valid period. Results stay in memory
// for a few minutes, or until the price check changes its mind. A result from
// before the first price check is not kept.
func (r *Reader) Summary(ctx context.Context, period Period) (Summary, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	version := r.matches.Version() // before reading, so a later change is noticed
	checked := r.allChecked()
	if saved, ok := r.saved[period]; ok && saved.version == version && time.Since(saved.loadedAt) < summaryAge {
		return saved.summary, nil
	}

	now := time.Now()
	from, to := TimeRange(period, now)
	totals, err := r.store.DailyTotals(ctx, from, to)
	if err != nil {
		return Summary{}, fmt.Errorf("load %s history: %w", period, err)
	}

	summary := Summary{
		Period:    period,
		From:      from,
		To:        to,
		Exchanges: r.exchanges,
		Rows:      buildRows(r.withoutWrongMatches(totals), r.hyperliquid),

		PricesChecked: checked,
	}
	if version > 0 {
		r.saved[period] = savedSummary{summary: summary, loadedAt: now, version: version}
	}
	return summary, nil
}

func (r *Reader) allChecked() bool {
	for _, name := range r.exchanges {
		if !r.matches.Checked(name) {
			return false
		}
	}
	return true
}

// withoutWrongMatches also leaves out exchanges whose prices were not
// compared yet, because their wrong matches are still unknown.
func (r *Reader) withoutWrongMatches(totals []store.DailyTotal) []store.DailyTotal {
	var right []store.DailyTotal
	for _, total := range totals {
		if total.Exchange == r.hyperliquid || r.matches.Allowed(total.Exchange, total.Coin) {
			right = append(right, total)
		}
	}
	return right
}

// buildRows compares every exchange with Hyperliquid, day by day.
func buildRows(totals []store.DailyTotal, hyperliquid string) []Row {
	type coinDay struct {
		coin string
		day  int64
	}
	hyperliquidRates := make(map[coinDay]float64)
	byCoin := make(map[string]Row)
	for _, total := range totals {
		if total.Exchange != hyperliquid {
			continue
		}
		hyperliquidRates[coinDay{total.Coin, total.Day}] = total.Rate

		row, ok := byCoin[total.Coin]
		if !ok {
			row = Row{Coin: total.Coin, Quotes: make(map[string]Quote)}
		}
		row.Hyperliquid += total.Rate
		row.Days++
		byCoin[total.Coin] = row
	}

	type coinExchange struct {
		coin     string
		exchange string
	}
	dailyGaps := make(map[coinExchange][]float64)
	for _, total := range totals {
		if total.Exchange == hyperliquid {
			continue
		}
		hyperliquidRate, ok := hyperliquidRates[coinDay{total.Coin, total.Day}]
		if !ok {
			continue // not a shared day
		}
		gap := funding.Gap(total.Rate, hyperliquidRate)

		quotes := byCoin[total.Coin].Quotes
		quote := quotes[total.Exchange]
		quote.Rate += total.Rate
		quote.Gap += gap
		quote.Days++
		if gap > minGap {
			quote.PositiveDays++
		}
		if gap < -minGap {
			quote.NegativeDays++
		}
		quotes[total.Exchange] = quote

		key := coinExchange{total.Coin, total.Exchange}
		dailyGaps[key] = append(dailyGaps[key], gap)
	}

	for key, gaps := range dailyGaps {
		quotes := byCoin[key.coin].Quotes
		quote := quotes[key.exchange]
		quote.TypicalGap = funding.Median(gaps)
		quotes[key.exchange] = quote
	}

	rows := []Row{} // not nil, so the JSON is an empty list and not null
	for _, row := range byCoin {
		rows = append(rows, row)
	}
	slices.SortFunc(rows, func(a, b Row) int {
		return strings.Compare(a.Coin, b.Coin)
	})
	return rows
}
