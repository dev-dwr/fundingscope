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
		market.Contract = r.Symbol
		markets = append(markets, market)
	}
	return markets, nil
}

const bitgetPaymentsURL = "https://api.bitget.com/api/v2/mix/market/history-fund-rate"

type bitgetPaymentsResponse struct {
	Code    string `json:"code"`
	Message string `json:"msg"`
	Data    []struct {
		Rate float64 `json:"fundingRate,string"`
		Time int64   `json:"fundingTime,string"` // milliseconds
	} `json:"data"`
}

// FetchBitgetPayments returns one page of older payments, newest first.
func FetchBitgetPayments(ctx context.Context, contract string, cursor Cursor) ([]Payment, error) {
	query := url.Values{
		"symbol":      {contract},
		"productType": {"usdt-futures"},
		"pageSize":    {"100"},
		"pageNo":      {strconv.Itoa(cursor.Page)},
	}
	data, err := get(ctx, bitgetPaymentsURL+"?"+query.Encode())
	if err != nil {
		return nil, fmt.Errorf("fetch bitget payments: %w", err)
	}
	return parseBitgetPayments(data)
}

func parseBitgetPayments(data []byte) ([]Payment, error) {
	var resp bitgetPaymentsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse bitget payments: %w", err)
	}
	if resp.Code != "00000" {
		return nil, fmt.Errorf("bitget error %s: %s", resp.Code, resp.Message)
	}

	var payments []Payment
	for _, item := range resp.Data {
		payments = append(payments, Payment{PaidAt: time.Unix(item.Time/1000, 0), Rate: item.Rate})
	}
	return payments, nil
}
