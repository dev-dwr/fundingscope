package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
)

const bitgetURL = "https://api.bitget.com/api/v2/mix/market/current-fund-rate?productType=usdt-futures"

type bitgetResponse struct {
	Code    string `json:"code"`
	Message string `json:"msg"`
	Data    []struct {
		Symbol      string `json:"symbol"`
		FundingRate string `json:"fundingRate"`
		Hours       string `json:"fundingRateInterval"`
	} `json:"data"`
}

// FetchBitget returns the current USDT markets from Bitget.
func FetchBitget(ctx context.Context) ([]Market, error) {
	data, err := get(ctx, bitgetURL)
	if err != nil {
		return nil, fmt.Errorf("fetch bitget: %w", err)
	}
	return parseBitget(data)
}

func parseBitget(data []byte) ([]Market, error) {
	var resp bitgetResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse bitget: %w", err)
	}
	if resp.Code != "00000" {
		return nil, fmt.Errorf("bitget error %s: %s", resp.Code, resp.Message)
	}

	var markets []Market
	for _, r := range resp.Data {
		coin, isUSDT := strings.CutSuffix(r.Symbol, "USDT")
		if !isUSDT || r.FundingRate == "" {
			continue
		}
		hours, err := strconv.Atoi(r.Hours)
		if err != nil {
			log.Printf("skip bitget %s: %v", r.Symbol, err)
			continue
		}
		market, err := newMarket(coin, r.FundingRate, hours)
		if err != nil {
			log.Printf("skip bitget %s: %v", r.Symbol, err)
			continue
		}
		markets = append(markets, market)
	}
	return markets, nil
}
