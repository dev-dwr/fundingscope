package collector

import (
	"context"
	"fmt"
	"log"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/dev-dwr/fundingscope/internal/exchange"
	"github.com/dev-dwr/fundingscope/internal/funding"
	"github.com/dev-dwr/fundingscope/internal/match"
	"github.com/dev-dwr/fundingscope/internal/swing"
)

const refreshTimeout = 10 * time.Second

// Quote is the hourly rate, mark price and open interest of one coin on one exchange.
type Quote struct {
	Rate            float64 `json:"rate"`
	Gap             float64 `json:"gap"`                       // compared to Hyperliquid
	MarkPrice       float64 `json:"markPrice,omitempty"`       // dollars for one coin, left out when unknown or old
	OpenInterestUSD float64 `json:"openInterestUsd,omitempty"` // left out when unknown
}

// Row is one coin with its rates on all exchanges.
type Row struct {
	Coin            string           `json:"coin"`
	Contract        string           `json:"-"` // Hyperliquid's own name, for example kPEPE
	OpenInterestUSD float64          `json:"openInterestUsd"`
	Hyperliquid     float64          `json:"hyperliquid"`
	MarkPrice       float64          `json:"markPrice,omitempty"` // on Hyperliquid, left out when unknown or old
	Quotes          map[string]Quote `json:"quotes"`              // key is the exchange name

	*swing.Swing // price swing of the last 30 days, left out when unknown
}

// Snapshot is all rates at one moment. Do not change it after it is built,
// because many readers share it.
type Snapshot struct {
	UpdatedAt time.Time `json:"updatedAt"`
	Exchanges []string  `json:"exchanges"`
	Rows      []Row     `json:"rows"`
}

// Cache keeps the last good snapshot in memory.
type Cache struct {
	hyperliquid Source
	others      []Source
	swings      *swing.Loader
	matches     *match.Checker

	mu       sync.RWMutex // protects snapshot
	snapshot Snapshot
}

// NewCache creates an empty cache. Call Run to fill it.
func NewCache(hyperliquid Source, others []Source, swings *swing.Loader, matches *match.Checker) *Cache {
	return &Cache{hyperliquid: hyperliquid, others: others, swings: swings, matches: matches}
}

// Run refreshes the cache right away, and then again after every interval,
// until ctx is cancelled.
func (c *Cache) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := c.Refresh(ctx); err != nil {
			log.Printf("refresh failed, keeping old rates: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Refresh loads all rates once. If Hyperliquid fails, the old snapshot stays,
// but without its prices.
func (c *Cache) Refresh(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, refreshTimeout)
	defer cancel()

	markets, err := c.hyperliquid.Fetch(ctx)
	if err != nil {
		c.dropPrices()
		return fmt.Errorf("load %s: %w", c.hyperliquid.Name, err)
	}
	otherMarkets := make([]map[string]exchange.Market, len(c.others))
	for i, loaded := range Collect(ctx, c.others) {
		otherMarkets[i] = marketsByCoin(c.matches.Filter(c.others[i].Name, markets, loaded))
	}
	snapshot := buildSnapshot(markets, c.others, otherMarkets)
	for i, m := range markets {
		snapshot.Rows[i].Swing = c.swings.Get(m.Contract)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.snapshot = snapshot
	return nil
}

// dropPrices replaces the snapshot with a copy that has no prices. The page
// compares prices right now, so old ones would be wrong.
func (c *Cache) dropPrices() {
	c.mu.Lock()
	defer c.mu.Unlock()

	rows := slices.Clone(c.snapshot.Rows)
	for i := range rows {
		rows[i].MarkPrice = 0
		rows[i].Quotes = maps.Clone(rows[i].Quotes)
		for name, quote := range rows[i].Quotes {
			quote.MarkPrice = 0
			rows[i].Quotes[name] = quote
		}
	}
	c.snapshot.Rows = rows
}

// Snapshot returns the last good snapshot. Its UpdatedAt is zero if
// nothing has loaded yet.
func (c *Cache) Snapshot() Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.snapshot
}

func buildSnapshot(markets []exchange.Market, others []Source, otherMarkets []map[string]exchange.Market) Snapshot {
	snapshot := Snapshot{UpdatedAt: time.Now()}
	for _, source := range others {
		snapshot.Exchanges = append(snapshot.Exchanges, source.Name)
	}

	for _, m := range markets {
		quotes := make(map[string]Quote)
		for i, source := range others {
			other, found := otherMarkets[i][m.Symbol]
			if !found {
				continue
			}
			quotes[source.Name] = Quote{
				Rate:            other.HourlyRate,
				Gap:             funding.Gap(other.HourlyRate, m.HourlyRate),
				MarkPrice:       currentPrice(other),
				OpenInterestUSD: other.OpenInterestUSD,
			}
		}
		snapshot.Rows = append(snapshot.Rows, Row{
			Coin:            m.Symbol,
			Contract:        m.Contract,
			OpenInterestUSD: m.OpenInterestUSD,
			Hyperliquid:     m.HourlyRate,
			MarkPrice:       currentPrice(m),
			Quotes:          quotes,
		})
	}
	return snapshot
}

// currentPrice returns 0 for an old price, so it is left out like an unknown one.
func currentPrice(m exchange.Market) float64 {
	if m.PriceIsOld {
		return 0
	}
	return m.MarkPrice
}
