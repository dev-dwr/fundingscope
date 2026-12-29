package exchange

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"sync"
	"time"
)

const (
	hyperliquidURL = "https://api.hyperliquid.xyz/info"

	// HyperliquidPageSize is the most payments one call returns.
	HyperliquidPageSize = 500
)

// Hyperliquid loads the coins, and the stocks and commodities of the xyz dex.
// It remembers the last good xyz markets.
type Hyperliquid struct {
	post func(ctx context.Context, request map[string]any) ([]byte, error)

	mu  sync.Mutex // protects xyz
	xyz []Market
}

// NewHyperliquid creates a Hyperliquid that has not loaded anything yet.
func NewHyperliquid() *Hyperliquid {
	return &Hyperliquid{post: postHyperliquid}
}

type hyperliquidMeta struct {
	Universe []struct {
		Name       string `json:"name"`
		IsDelisted bool   `json:"isDelisted"`
	} `json:"universe"`
}

type hyperliquidStats struct {
	Funding      float64 `json:"funding,string"`
	OpenInterest float64 `json:"openInterest,string"`
	MarkPrice    float64 `json:"markPx,string"`
}

type hyperliquidPayment struct {
	Rate float64 `json:"fundingRate,string"`
	Time int64   `json:"time"` // milliseconds
}

type hyperliquidCandle struct {
	Time int64   `json:"t"` // start of the day, in milliseconds
	Open float64 `json:"o,string"`
	High float64 `json:"h,string"`
	Low  float64 `json:"l,string"`
}

// Fetch returns the current markets, stocks and commodities first. If only the
// xyz dex fails, its last good markets are used.
func (h *Hyperliquid) Fetch(ctx context.Context) ([]Market, error) {
	xyz := make(chan []Market, 1)
	go func() { xyz <- h.fetchXYZ(ctx) }()

	data, err := h.post(ctx, map[string]any{"type": "metaAndAssetCtxs"})
	if err != nil {
		return nil, fmt.Errorf("fetch hyperliquid: %w", err)
	}
	coins, err := parseHyperliquid(data)
	if err != nil {
		return nil, err
	}
	return slices.Concat(<-xyz, coins), nil
}

func (h *Hyperliquid) fetchXYZ(ctx context.Context) []Market {
	ctx, cancel := context.WithTimeout(ctx, extraTimeout)
	defer cancel()
	markets, err := h.loadXYZ(ctx)

	h.mu.Lock()
	defer h.mu.Unlock()
	if err != nil {
		log.Printf("hyperliquid stocks and commodities, keeping old values: %v", err)
		return withOldPrices(h.xyz)
	}
	h.xyz = markets
	return markets
}

// withOldPrices returns a copy where all prices are marked as old. The prices
// stay, because the match package still needs them.
func withOldPrices(markets []Market) []Market {
	old := slices.Clone(markets)
	for i := range old {
		old[i].PriceIsOld = true
	}
	return old
}

func (h *Hyperliquid) loadXYZ(ctx context.Context) ([]Market, error) {
	data, err := h.post(ctx, map[string]any{"type": "metaAndAssetCtxs", "dex": "xyz"})
	if err != nil {
		return nil, err
	}
	all, err := parseHyperliquid(data)
	if err != nil {
		return nil, err
	}
	markets := onlyFollowed(all)
	if len(markets) == 0 {
		return nil, errors.New("no known markets in the answer")
	}
	return markets, nil
}

// FetchHyperliquidPayments returns one page of payments made after the given
// time, oldest first.
func FetchHyperliquidPayments(ctx context.Context, contract string, after time.Time) ([]Payment, error) {
	data, err := postHyperliquid(ctx, map[string]any{
		"type":      "fundingHistory",
		"coin":      contract,
		"startTime": after.Add(time.Second).UnixMilli(),
	})
	if err != nil {
		return nil, fmt.Errorf("fetch hyperliquid payments: %w", err)
	}
	return parseHyperliquidPayments(data)
}

// FetchHyperliquidDailyCandles returns the candles of all days between from
// and to, oldest first. Both times must be midnight in UTC.
func FetchHyperliquidDailyCandles(ctx context.Context, contract string, from, to time.Time) ([]Candle, error) {
	data, err := postHyperliquid(ctx, map[string]any{
		"type": "candleSnapshot",
		"req": map[string]any{
			"coin":      contract,
			"interval":  "1d",
			"startTime": from.UnixMilli(),
			"endTime":   to.UnixMilli() - 1, // without the day that starts at to
		},
	})
	if err != nil {
		return nil, fmt.Errorf("fetch hyperliquid candles: %w", err)
	}
	return parseHyperliquidCandles(data)
}

func postHyperliquid(ctx context.Context, request map[string]any) ([]byte, error) {
	body, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("create request body: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, hyperliquidURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	return send(req)
}

// parseHyperliquid reads the answer of the "metaAndAssetCtxs" request.
//
// Hyperliquid sends one list with two different items:
//
//	[
//	  {"universe": [{"name": "BTC"}, {"name": "MATIC", "isDelisted": true}]},
//	  [
//	    {"funding": "0.0000125", "openInterest": "100", "markPx": "90000"},
//	    {"funding": "0", "openInterest": "0", "markPx": "0.3"}
//	  ]
//	]
//
// Both items use the same order, so stats[0] belongs to universe[0].
// Funding is already an hourly rate, and open interest is in coins.
func parseHyperliquid(data []byte) ([]Market, error) {
	var meta hyperliquidMeta     // first item: coin names
	var stats []hyperliquidStats // second item: numbers for each coin

	// The two items have different types, so we give Go one target for each.
	parts := []any{&meta, &stats}
	if err := json.Unmarshal(data, &parts); err != nil {
		return nil, fmt.Errorf("parse hyperliquid: %w", err)
	}
	if len(meta.Universe) != len(stats) {
		return nil, fmt.Errorf("parse hyperliquid: %d names but %d stats", len(meta.Universe), len(stats))
	}

	var markets []Market
	for i, coin := range meta.Universe {
		if coin.IsDelisted {
			continue
		}
		symbol, unit := splitUnit(coin.Name)
		markets = append(markets, Market{
			Symbol:          symbol,
			Contract:        coin.Name,
			HourlyRate:      stats[i].Funding,
			MarkPrice:       stats[i].MarkPrice / unit,
			OpenInterestUSD: stats[i].OpenInterest * stats[i].MarkPrice, // coins to dollars
		})
	}
	return markets, nil
}

func parseHyperliquidPayments(data []byte) ([]Payment, error) {
	var items []hyperliquidPayment
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("parse hyperliquid payments: %w", err)
	}

	var payments []Payment
	for _, item := range items {
		payments = append(payments, Payment{
			PaidAt: time.Unix(item.Time/1000, 0), // milliseconds to seconds
			Rate:   item.Rate,
		})
	}
	return payments, nil
}

func parseHyperliquidCandles(data []byte) ([]Candle, error) {
	var items []hyperliquidCandle
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("parse hyperliquid candles: %w", err)
	}

	var candles []Candle
	for _, item := range items {
		// We divide by these prices later, so they can't be zero.
		if item.Open <= 0 || item.High <= 0 || item.Low <= 0 {
			return nil, fmt.Errorf("parse hyperliquid candles: invalid price in %+v", item)
		}
		candles = append(candles, Candle{
			Day:  time.UnixMilli(item.Time).UTC(),
			Open: item.Open,
			High: item.High,
			Low:  item.Low,
		})
	}
	return candles, nil
}
