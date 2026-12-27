package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const hyperliquidURL = "https://api.hyperliquid.xyz/info"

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
	var meta hyperliquidMeta
	var stats []hyperliquidStats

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
		markets = append(markets, Market{
			Symbol:          coin.Name,
			HourlyRate:      stats[i].Funding,
			OpenInterestUSD: stats[i].OpenInterest * stats[i].MarkPrice,
		})
	}
	return markets, nil
}

// FetchHyperliquid returns the current markets from Hyperliquid.
func FetchHyperliquid(ctx context.Context) ([]Market, error) {
	body := strings.NewReader(`{"type":"metaAndAssetCtxs"}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, hyperliquidURL, body)
	if err != nil {
		return nil, fmt.Errorf("create hyperliquid request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call hyperliquid: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("call hyperliquid: status %s", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read hyperliquid: %w", err)
	}
	return parseHyperliquid(data)
}
