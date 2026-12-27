package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
)

const (
	okxURL = "https://www.okx.com/api/v5/public/funding-rate?instId=ANY"

	millisecondsPerHour = 60 * 60 * 1000
)

type okxResponse struct {
	Code    string `json:"code"`
	Message string `json:"msg"`
	Data    []struct {
		Symbol      string `json:"instId"`
		FundingRate string `json:"fundingRate"`
		Time        string `json:"fundingTime"`
		NextTime    string `json:"nextFundingTime"`
	} `json:"data"`
}

// FetchOKX returns the current USDT markets from OKX.
func FetchOKX(ctx context.Context) ([]Market, error) {
	data, err := get(ctx, okxURL)
	if err != nil {
		return nil, fmt.Errorf("fetch okx: %w", err)
	}
	return parseOKX(data)
}

func parseOKX(data []byte) ([]Market, error) {
	var resp okxResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse okx: %w", err)
	}
	// OKX can send an error with HTTP status 200.
	if resp.Code != "0" {
		return nil, fmt.Errorf("okx error %s: %s", resp.Code, resp.Message)
	}

	var markets []Market
	for _, r := range resp.Data {
		coin, isUSDT := strings.CutSuffix(r.Symbol, "-USDT-SWAP")
		if !isUSDT || r.FundingRate == "" {
			continue
		}
		hours, err := okxHours(r.Time, r.NextTime)
		if err != nil {
			log.Printf("skip okx %s: %v", r.Symbol, err)
			continue
		}
		market, err := newMarket(coin, r.FundingRate, hours)
		if err != nil {
			log.Printf("skip okx %s: %v", r.Symbol, err)
			continue
		}
		markets = append(markets, market)
	}
	return markets, nil
}

// okxHours works out the funding interval from two payment times in
// milliseconds, because OKX does not send the interval itself.
func okxHours(current, next string) (int, error) {
	start, err := strconv.ParseInt(current, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse funding time: %w", err)
	}
	end, err := strconv.ParseInt(next, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse next funding time: %w", err)
	}
	return int((end - start) / millisecondsPerHour), nil
}
