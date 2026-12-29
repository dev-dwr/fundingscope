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
	okxURL             = "https://www.okx.com/api/v5/public/funding-rate?instId=ANY"
	okxOpenInterestURL = "https://www.okx.com/api/v5/public/open-interest?instType=SWAP"
	okxPricesURL       = "https://www.okx.com/api/v5/public/mark-price?instType=SWAP"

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

type okxOpenInterestResponse struct {
	Code    string `json:"code"`
	Message string `json:"msg"`
	Data    []struct {
		Symbol       string `json:"instId"`
		OpenInterest string `json:"oiUsd"` // one side
	} `json:"data"`
}

type okxPricesResponse struct {
	Code    string `json:"code"`
	Message string `json:"msg"`
	Data    []struct {
		Symbol    string `json:"instId"`
		MarkPrice string `json:"markPx"`
	} `json:"data"`
}

// FetchOKX returns the current USDT markets from OKX.
func FetchOKX(ctx context.Context) ([]Market, error) {
	openInterest := startExtra(ctx, "okx open interest is", okxOpenInterestURL, parseOKXOpenInterest)
	prices := startExtra(ctx, "okx prices are", okxPricesURL, parseOKXPrices)
	data, err := get(ctx, okxURL)
	if err != nil {
		return nil, fmt.Errorf("fetch okx: %w", err)
	}
	return parseOKX(data, <-openInterest, <-prices)
}

func parseOKX(data []byte, openInterest, prices map[string]float64) ([]Market, error) {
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
		market, err := newMarket("OKX", coin, r.FundingRate, hours, prices[r.Symbol])
		if err != nil {
			log.Printf("skip okx %s: %v", r.Symbol, err)
			continue
		}
		market.Contract = r.Symbol
		market.OpenInterestUSD = openInterest[r.Symbol]
		markets = append(markets, market)
	}
	return markets, nil
}

// parseOKXOpenInterest returns the open interest in dollars by contract.
func parseOKXOpenInterest(data []byte) (map[string]float64, error) {
	var resp okxOpenInterestResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse okx open interest: %w", err)
	}
	if resp.Code != "0" {
		return nil, fmt.Errorf("okx open interest error %s: %s", resp.Code, resp.Message)
	}

	openInterest := make(map[string]float64)
	for _, item := range resp.Data {
		openInterest[item.Symbol] = numberOrZero(item.OpenInterest)
	}
	return openInterest, nil
}

// parseOKXPrices returns the mark price of one unit by contract.
func parseOKXPrices(data []byte) (map[string]float64, error) {
	var resp okxPricesResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse okx prices: %w", err)
	}
	if resp.Code != "0" {
		return nil, fmt.Errorf("okx prices error %s: %s", resp.Code, resp.Message)
	}

	prices := make(map[string]float64)
	for _, item := range resp.Data {
		prices[item.Symbol] = numberOrZero(item.MarkPrice)
	}
	return prices, nil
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

const okxPaymentsURL = "https://www.okx.com/api/v5/public/funding-rate-history"

type okxPaymentsResponse struct {
	Code    string `json:"code"`
	Message string `json:"msg"`
	Data    []struct {
		Rate float64 `json:"realizedRate,string"` // the rate that was really charged
		Time int64   `json:"fundingTime,string"`  // milliseconds
	} `json:"data"`
}

// FetchOKXPayments returns one page of older payments, newest first.
func FetchOKXPayments(ctx context.Context, contract string, cursor Cursor) ([]Payment, error) {
	query := url.Values{
		"instId": {contract},
		"after":  {strconv.FormatInt(cursor.Before.UnixMilli(), 10)}, // OKX: "after" means older
		"limit":  {"100"},
	}
	data, err := get(ctx, okxPaymentsURL+"?"+query.Encode())
	if err != nil {
		return nil, fmt.Errorf("fetch okx payments: %w", err)
	}
	return parseOKXPayments(data)
}

func parseOKXPayments(data []byte) ([]Payment, error) {
	var resp okxPaymentsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse okx payments: %w", err)
	}
	if resp.Code != "0" {
		return nil, fmt.Errorf("okx error %s: %s", resp.Code, resp.Message)
	}

	var payments []Payment
	for _, item := range resp.Data {
		payments = append(payments, Payment{PaidAt: time.Unix(item.Time/1000, 0), Rate: item.Rate})
	}
	return payments, nil
}
