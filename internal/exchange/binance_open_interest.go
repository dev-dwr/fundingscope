package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"net/url"
	"strconv"
	"time"
)

const (
	binanceOpenInterestURL = "https://fapi.binance.com/fapi/v1/openInterest"

	// binancePause is the wait before each open interest call.
	binancePause = 100 * time.Millisecond

	binanceCallTimeout = 10 * time.Second

	// binanceMaxFailures stops a round after this many errors in a row.
	binanceMaxFailures = 3
)

// RunOpenInterest loads the open interest right away, and then again after
// every interval, until ctx is cancelled. Binance needs one call per
// contract, so this runs in the background and the rates never wait for it.
// Only the markets that Hyperliquid has too are loaded.
func (b *Binance) RunOpenInterest(ctx context.Context, interval time.Duration, hyperliquid *Hyperliquid) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		contracts, err := b.contractsOnHyperliquid(ctx, hyperliquid)
		if err != nil {
			log.Printf("binance open interest, keeping old values: %v", err)
		} else {
			b.refreshOpenInterest(ctx, contracts, fetchBinanceOpenInterest)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// contractsOnHyperliquid returns the Binance contracts of all coins that
// Hyperliquid has too.
func (b *Binance) contractsOnHyperliquid(ctx context.Context, hyperliquid *Hyperliquid) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, binanceCallTimeout)
	defer cancel()

	onHyperliquid, err := hyperliquid.Fetch(ctx)
	if err != nil {
		return nil, err
	}
	wanted := make(map[string]bool)
	for _, m := range onHyperliquid {
		wanted[m.Symbol] = true
	}

	markets, err := b.Fetch(ctx)
	if err != nil {
		return nil, err
	}
	var contracts []string
	for _, m := range XYZFirst(markets) {
		if wanted[m.Symbol] {
			contracts = append(contracts, m.Contract)
		}
	}
	return contracts, nil
}

// refreshOpenInterest loads one contract after another. A contract that
// fails keeps its old value.
func (b *Binance) refreshOpenInterest(
	ctx context.Context,
	contracts []string,
	load func(ctx context.Context, contract string) (float64, error),
) {
	failures := 0
	for _, contract := range contracts {
		select {
		case <-ctx.Done():
			return
		case <-time.After(binancePause):
		}

		coins, err := load(ctx, contract)
		if ctx.Err() != nil {
			return // the program is stopping
		}
		if err == nil {
			failures = 0
			b.saveOpenInterest(contract, coins)
			continue
		}

		log.Printf("binance open interest %s: %v", contract, err)
		failures++
		if failures == binanceMaxFailures {
			log.Print("binance open interest: too many errors, waiting for the next round")
			return
		}
	}
}

func (b *Binance) saveOpenInterest(contract string, coins float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.openInterest[contract] = coins
}

// savedOpenInterest returns a copy, so the caller can read it without a lock.
func (b *Binance) savedOpenInterest() map[string]float64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return maps.Clone(b.openInterest)
}

// fetchBinanceOpenInterest returns the open interest of one contract in coins.
func fetchBinanceOpenInterest(ctx context.Context, contract string) (float64, error) {
	ctx, cancel := context.WithTimeout(ctx, binanceCallTimeout)
	defer cancel()

	data, err := get(ctx, binanceOpenInterestURL+"?symbol="+url.QueryEscape(contract))
	if err != nil {
		return 0, err
	}
	return parseBinanceOpenInterest(data)
}

func parseBinanceOpenInterest(data []byte) (float64, error) {
	var resp struct {
		OpenInterest string `json:"openInterest"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return 0, fmt.Errorf("parse binance open interest: %w", err)
	}
	coins, err := strconv.ParseFloat(resp.OpenInterest, 64)
	if err != nil {
		return 0, fmt.Errorf("parse binance open interest: %w", err)
	}
	return coins, nil
}
