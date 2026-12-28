package history

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/dev-dwr/fundingscope/internal/funding"
	"github.com/dev-dwr/fundingscope/internal/store"
)

const (
	// summaryAge is how long a summary stays in memory.
	summaryAge = 5 * time.Minute

	// minGap keeps rounding errors from counting as a positive gap.
	minGap = 1e-9
)

// Quote compares one exchange with Hyperliquid. It covers only the days when
// both have payments.
type Quote struct {
	Rate         float64 `json:"rate"`
	Gap          float64 `json:"gap"` // Rate minus Hyperliquid's rate
	PositiveDays int     `json:"positiveDays"`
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

// Summary is the paid funding for all coins in the last full UTC days.
type Summary struct {
	Days      int       `json:"days"`
	From      time.Time `json:"from"`
	To        time.Time `json:"to"`
	Exchanges []string  `json:"exchanges"`
	Rows      []Row     `json:"rows"`
}

type savedSummary struct {
	summary  Summary
	loadedAt time.Time
}

// Reader makes summaries from the payments database.
type Reader struct {
	store       *store.Store
	hyperliquid string
	exchanges   []string

	mu    sync.Mutex
	saved map[int]savedSummary // key is the number of days
}

// NewReader creates a Reader that compares the others with Hyperliquid.
func NewReader(db *store.Store, hyperliquid Source, others []Source) *Reader {
	exchanges := []string{}
	for _, source := range others {
		exchanges = append(exchanges, source.Name)
	}
	return &Reader{
		store:       db,
		hyperliquid: hyperliquid.Name,
		exchanges:   exchanges,
		saved:       make(map[int]savedSummary),
	}
}

// Summary returns the funding paid in the last full UTC days. Today is not
// included. Results stay in memory for a few minutes.
func (r *Reader) Summary(ctx context.Context, days int) (Summary, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if saved, ok := r.saved[days]; ok && time.Since(saved.loadedAt) < summaryAge {
		return saved.summary, nil
	}

	now := time.Now()
	to := now.UTC().Truncate(24 * time.Hour) // the last UTC midnight
	from := to.AddDate(0, 0, -days)
	totals, err := r.store.DailyTotals(ctx, from, to)
	if err != nil {
		return Summary{}, fmt.Errorf("load %d days of history: %w", days, err)
	}

	summary := Summary{
		Days:      days,
		From:      from,
		To:        to,
		Exchanges: r.exchanges,
		Rows:      buildRows(totals, r.hyperliquid),
	}
	r.saved[days] = savedSummary{summary: summary, loadedAt: now}
	return summary, nil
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
		quotes[total.Exchange] = quote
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
