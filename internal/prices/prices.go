// Package prices loads the daily prices for the simulation.
package prices

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/dev-dwr/fundingscope/internal/exchange"
	"github.com/dev-dwr/fundingscope/internal/history"
)

const (
	// maxAge is how long prices stay in memory.
	maxAge = time.Hour

	callTimeout = 15 * time.Second
)

// Day is the highest and lowest price of one UTC day.
type Day struct {
	Date string  `json:"date"` // for example 2026-12-05
	High float64 `json:"high"`
	Low  float64 `json:"low"`
}

// Prices are the daily prices of one coin. A new coin can have fewer days
// than the period.
type Prices struct {
	From       time.Time `json:"from"`
	To         time.Time `json:"to"`
	StartPrice float64   `json:"startPrice"` // when the first day opened
	Days       []Day     `json:"days"`       // oldest first
}

// LoadCandles returns the daily candles between two times, oldest first.
type LoadCandles func(ctx context.Context, contract string, from, to time.Time) ([]exchange.Candle, error)

type key struct {
	contract string
	period   history.Period
}

type savedPrices struct {
	prices   Prices
	loadedAt time.Time
}

// Reader loads prices when someone asks for them.
type Reader struct {
	load LoadCandles
	now  func() time.Time // tests use their own clock

	mu    sync.Mutex // protects saved
	saved map[key]savedPrices
}

// NewReader creates a Reader with nothing in memory.
func NewReader(load LoadCandles) *Reader {
	return &Reader{load: load, now: time.Now, saved: make(map[key]savedPrices)}
}

// Prices returns the prices of a contract, for example kPEPE, for the same
// days as the history of a valid period.
func (r *Reader) Prices(ctx context.Context, contract string, period history.Period) (Prices, error) {
	now := r.now()
	from, to := history.TimeRange(period, now)
	k := key{contract, period}

	// After a new day starts, the saved prices are for the wrong days.
	saved, ok := r.get(k)
	if ok && now.Sub(saved.loadedAt) < maxAge && saved.prices.From.Equal(from) {
		return saved.prices, nil
	}

	// No lock here, so a slow call doesn't block other coins.
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	candles, err := r.load(ctx, contract, from, to)
	if err != nil {
		return Prices{}, fmt.Errorf("load %s prices: %w", contract, err)
	}
	if len(candles) == 0 {
		return Prices{}, fmt.Errorf("load %s prices: no days found", contract)
	}

	prices := Prices{From: from, To: to, StartPrice: candles[0].Open}
	for _, c := range candles {
		prices.Days = append(prices.Days, Day{
			Date: c.Day.Format(time.DateOnly),
			High: c.High,
			Low:  c.Low,
		})
	}
	r.save(k, savedPrices{prices: prices, loadedAt: now})
	return prices, nil
}

func (r *Reader) get(k key) (savedPrices, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	saved, ok := r.saved[k]
	return saved, ok
}

func (r *Reader) save(k key, saved savedPrices) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.saved[k] = saved
}
