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

const (
	bitgetURL        = "https://api.bitget.com/api/v2/mix/market/current-fund-rate?productType=usdt-futures"
	bitgetTickersURL = "https://api.bitget.com/api/v2/mix/market/tickers?productType=usdt-futures"
)

type bitgetResponse struct {
	Code    string `json:"code"`
	Message string `json:"msg"`
	Data    []struct {
		Symbol      string `json:"symbol"`
		FundingRate string `json:"fundingRate"`
		Hours       string `json:"fundingRateInterval"`
	} `json:"data"`
}

type bitgetTickersResponse struct {
	Code    string `json:"code"`
	Message string `json:"msg"`
	Data    []struct {
		Symbol    string `json:"symbol"`
		Holding   string `json:"holdingAmount"` // in coins, longs plus shorts
		MarkPrice string `json:"markPrice"`
	} `json:"data"`
}

// bitgetTicker is the part of a ticker that we use.
type bitgetTicker struct {
	openInterestUSD float64 // one side
	markPrice       float64 // for one unit
}

// FetchBitget returns the current USDT markets from Bitget.
func FetchBitget(ctx context.Context) ([]Market, error) {
	tickers := startExtra(ctx, "bitget open interest and prices are", bitgetTickersURL, parseBitgetTickers)
	data, err := get(ctx, bitgetURL)
	if err != nil {
		return nil, fmt.Errorf("fetch bitget: %w", err)
	}
	return parseBitget(data, <-tickers)
}

func parseBitget(data []byte, tickers map[string]bitgetTicker) ([]Market, error) {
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
		ticker := tickers[r.Symbol] // zeros when unknown
		market, err := newMarket("Bitget", coin, r.FundingRate, hours, ticker.markPrice)
		if err != nil {
			log.Printf("skip bitget %s: %v", r.Symbol, err)
			continue
		}
		market.Contract = r.Symbol
		market.OpenInterestUSD = ticker.openInterestUSD
		markets = append(markets, market)
	}
	return markets, nil
}

// parseBitgetTickers returns the open interest and the price by contract.
func parseBitgetTickers(data []byte) (map[string]bitgetTicker, error) {
	var resp bitgetTickersResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse bitget tickers: %w", err)
	}
	if resp.Code != "00000" {
		return nil, fmt.Errorf("bitget tickers error %s: %s", resp.Code, resp.Message)
	}

	tickers := make(map[string]bitgetTicker)
	for _, item := range resp.Data {
		price := numberOrZero(item.MarkPrice)
		tickers[item.Symbol] = bitgetTicker{
			// Bitget adds longs and shorts together, so half of it is one side.
			openInterestUSD: numberOrZero(item.Holding) * price / 2,
			markPrice:       price,
		}
	}
	return tickers, nil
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
