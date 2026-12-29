package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"strings"
	"time"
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
			MarkPrice   string `json:"markPrice"`
			// OpenInterest is in dollars and counts one side.
			OpenInterest string `json:"singleOpenInterestValue"`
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
		market, err := newMarket("Bybit", coin, r.FundingRate, hours, numberOrZero(r.MarkPrice))
		if err != nil {
			log.Printf("skip bybit %s: %v", r.Symbol, err)
			continue
		}
		market.Contract = r.Symbol
		market.OpenInterestUSD = numberOrZero(r.OpenInterest)
		markets = append(markets, market)
	}
	return markets, nil
}

const bybitPaymentsURL = "https://api.bybit.com/v5/market/funding/history"

type bybitPaymentsResponse struct {
	Code    int    `json:"retCode"`
	Message string `json:"retMsg"`
	Result  struct {
		List []struct {
			Rate float64 `json:"fundingRate,string"`
			Time int64   `json:"fundingRateTimestamp,string"` // milliseconds
		} `json:"list"`
	} `json:"result"`
}

// FetchBybitPayments returns one page of older payments, newest first.
func FetchBybitPayments(ctx context.Context, contract string, cursor Cursor) ([]Payment, error) {
	query := url.Values{
		"category": {"linear"},
		"symbol":   {contract},
		"endTime":  {strconv.FormatInt(cursor.Before.UnixMilli()-1, 10)},
		"limit":    {"200"},
	}
	data, err := get(ctx, bybitPaymentsURL+"?"+query.Encode())
	if err != nil {
		return nil, fmt.Errorf("fetch bybit payments: %w", err)
	}
	return parseBybitPayments(data)
}

func parseBybitPayments(data []byte) ([]Payment, error) {
	var resp bybitPaymentsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse bybit payments: %w", err)
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("bybit error %d: %s", resp.Code, resp.Message)
	}

	var payments []Payment
	for _, item := range resp.Result.List {
		payments = append(payments, Payment{PaidAt: time.Unix(item.Time/1000, 0), Rate: item.Rate})
	}
	return payments, nil
}
