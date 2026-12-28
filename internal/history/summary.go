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
	Gap          float64 `json:"gap"`        // Rate minus Hyperliquid's rate
	TypicalGap   float64 `json:"typicalGap"` // median of the daily gaps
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

// Summary is the paid funding for all coins in one period.
type Summary struct {
	Period    Period    `json:"period"`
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
	saved map[Period]savedSummary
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
		saved:       make(map[Period]savedSummary),
	}
}

// Summary returns the funding paid in a valid period. Results stay in memory
// for a few minutes.
func (r *Reader) Summary(ctx context.Context, period Period) (Summary, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if saved, ok := r.saved[period]; ok && time.Since(saved.loadedAt) < summaryAge {
		return saved.summary, nil
	}

	now := time.Now()
	from, to := timeRange(period, now)
	totals, err := r.store.DailyTotals(ctx, from, to)
	if err != nil {
		return Summary{}, fmt.Errorf("load %s history: %w", period, err)
	}

	summary := Summary{
		Period:    period,
		From:      from,
		To:        to,
		Exchanges: r.exchanges,
		Rows:      buildRows(totals, r.hyperliquid),
	}
	r.saved[period] = savedSummary{summary: summary, loadedAt: now}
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
		quotes[total.Exchange] = quote

		key := coinExchange{total.Coin, total.Exchange}
		dailyGaps[key] = append(dailyGaps[key], gap)
	}

	for key, gaps := range dailyGaps {
		quotes := byCoin[key.coin].Quotes
		quote := quotes[key.exchange]
		quote.TypicalGap = median(gaps)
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

// median returns the middle value, or the average of the two middle values
// when the number of values is even. It needs at least one value.
func median(values []float64) float64 {
	sorted := slices.Sorted(slices.Values(values))
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return (sorted[middle-1] + sorted[middle]) / 2
}
