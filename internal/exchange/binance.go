package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/dev-dwr/fundingscope/internal/funding"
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
// It does not set OpenInterestUSD.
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

		rate, err := strconv.ParseFloat(r.FundingRate, 64)
		if err != nil {
			return nil, fmt.Errorf("parse binance %s: %w", r.Symbol, err)
		}
		hours, found := hoursBySymbol[r.Symbol]
		if !found {
			hours = binanceDefaultHours
		}
		hourly, err := funding.HourlyRate(rate, hours)
		if err != nil {
			return nil, fmt.Errorf("parse binance %s: %w", r.Symbol, err)
		}

		markets = append(markets, Market{Symbol: binanceSymbol(coin), HourlyRate: hourly})
	}
	return markets, nil
}

// binanceSymbol changes a Binance name to the Hyperliquid one,
// for example 1000PEPE to kPEPE.
func binanceSymbol(coin string) string {
	if name, found := strings.CutPrefix(coin, "1000"); found {
		return "k" + name
	}
	return coin
}
