package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

const (
	binanceRatesURL     = "https://fapi.binance.com/fapi/v1/premiumIndex"
	binanceIntervalsURL = "https://fapi.binance.com/fapi/v1/fundingInfo"

	// binanceDefaultHours is used for coins missing from fundingInfo.
	binanceDefaultHours = 8
)

type binanceRate struct {
	Symbol      string `json:"symbol"`
	FundingRate string `json:"lastFundingRate"`
}

type binanceInterval struct {
	Symbol string `json:"symbol"`
	Hours  int    `json:"fundingIntervalHours"`
}

// FetchBinance returns the current USDT markets from Binance.
func FetchBinance(ctx context.Context) ([]Market, error) {
	rates, err := get(ctx, binanceRatesURL)
	if err != nil {
		return nil, fmt.Errorf("fetch binance rates: %w", err)
	}
	intervals, err := get(ctx, binanceIntervalsURL)
	if err != nil {
		return nil, fmt.Errorf("fetch binance intervals: %w", err)
	}
	return parseBinance(rates, intervals)
}

func parseBinance(ratesData, intervalsData []byte) ([]Market, error) {
	var rates []binanceRate
	if err := json.Unmarshal(ratesData, &rates); err != nil {
		return nil, fmt.Errorf("parse binance rates: %w", err)
	}
	var intervals []binanceInterval
	if err := json.Unmarshal(intervalsData, &intervals); err != nil {
		return nil, fmt.Errorf("parse binance intervals: %w", err)
	}

	hoursBySymbol := make(map[string]int)
	for _, interval := range intervals {
		hoursBySymbol[interval.Symbol] = interval.Hours
	}

	var markets []Market
	for _, r := range rates {
		// Skip contracts not priced in USDT, dated ones, and empty rates.
		coin, isUSDT := strings.CutSuffix(r.Symbol, "USDT")
		if !isUSDT || r.FundingRate == "" {
			continue
		}
		hours, found := hoursBySymbol[r.Symbol]
		if !found {
			hours = binanceDefaultHours
		}
		market, err := newMarket(coin, r.FundingRate, hours)
		if err != nil {
			log.Printf("skip binance %s: %v", r.Symbol, err)
			continue
		}
		markets = append(markets, market)
	}
	return markets, nil
}
