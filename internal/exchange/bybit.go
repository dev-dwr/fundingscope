package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
)

const bybitURL = "https://api.bybit.com/v5/market/tickers?category=linear"

type bybitResponse struct {
	Code    int    `json:"retCode"`
	Message string `json:"retMsg"`
	Result  struct {
		List []struct {
			Symbol      string `json:"symbol"`
			FundingRate string `json:"fundingRate"`
			Hours       string `json:"fundingIntervalHour"`
		} `json:"list"`
	} `json:"result"`
}

// FetchBybit returns the current USDT markets from Bybit.
func FetchBybit(ctx context.Context) ([]Market, error) {
	data, err := get(ctx, bybitURL)
	if err != nil {
		return nil, fmt.Errorf("fetch bybit: %w", err)
	}
	return parseBybit(data)
}

func parseBybit(data []byte) ([]Market, error) {
	var resp bybitResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse bybit: %w", err)
	}
	// Bybit can send an error with HTTP status 200.
	if resp.Code != 0 {
		return nil, fmt.Errorf("bybit error %d: %s", resp.Code, resp.Message)
	}

	var markets []Market
	for _, r := range resp.Result.List {
		// Skip contracts not priced in USDT, dated ones, and empty rates.
		coin, isUSDT := strings.CutSuffix(r.Symbol, "USDT")
		if !isUSDT || r.FundingRate == "" {
			continue
		}
		hours, err := strconv.Atoi(r.Hours)
		if err != nil {
			log.Printf("skip bybit %s: %v", r.Symbol, err)
			continue
		}
		market, err := newMarket(coin, r.FundingRate, hours)
		if err != nil {
			log.Printf("skip bybit %s: %v", r.Symbol, err)
			continue
		}
		markets = append(markets, market)
	}
	return markets, nil
}
