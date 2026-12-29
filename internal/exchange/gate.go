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
	gateURL = "https://api.gateio.ws/api/v4/futures/usdt/contracts"

	secondsPerHour = 60 * 60
)

type gateContract struct {
	Symbol          string  `json:"name"`
	FundingRate     string  `json:"funding_rate"`
	IntervalSeconds int     `json:"funding_interval"`
	InDelisting     bool    `json:"in_delisting"`
	PositionSize    float64 `json:"position_size"`     // in contracts, one side
	ContractSize    string  `json:"quanto_multiplier"` // coins in one contract
	MarkPrice       string  `json:"mark_price"`
}

// FetchGate returns the current USDT markets from Gate.
func FetchGate(ctx context.Context) ([]Market, error) {
	data, err := get(ctx, gateURL)
	if err != nil {
		return nil, fmt.Errorf("fetch gate: %w", err)
	}
	return parseGate(data)
}

func parseGate(data []byte) ([]Market, error) {
	var contracts []gateContract
	if err := json.Unmarshal(data, &contracts); err != nil {
		return nil, fmt.Errorf("parse gate: %w", err)
	}

	var markets []Market
	for _, c := range contracts {
		coin, isUSDT := strings.CutSuffix(c.Symbol, "_USDT")
		if !isUSDT || c.InDelisting || c.FundingRate == "" {
			continue
		}
		market, err := newMarket("Gate", coin, c.FundingRate, c.IntervalSeconds/secondsPerHour, numberOrZero(c.MarkPrice))
		if err != nil {
			log.Printf("skip gate %s: %v", c.Symbol, err)
			continue
		}
		market.Contract = c.Symbol
		market.OpenInterestUSD = c.PositionSize * numberOrZero(c.ContractSize) * numberOrZero(c.MarkPrice)
		markets = append(markets, market)
	}
	return markets, nil
}

const (
	gatePaymentsURL = "https://api.gateio.ws/api/v4/futures/usdt/funding_rate"

	// gateWindow is how far back one request looks.
	gateWindow = 90 * 24 * time.Hour
)

type gatePayment struct {
	Rate float64 `json:"r,string"`
	Time int64   `json:"t"` // seconds
}

// FetchGatePayments returns one page of older payments, newest first.
func FetchGatePayments(ctx context.Context, contract string, cursor Cursor) ([]Payment, error) {
	query := url.Values{
		"contract": {contract},
		"from":     {strconv.FormatInt(cursor.Before.Add(-gateWindow).Unix(), 10)},
		"to":       {strconv.FormatInt(cursor.Before.Unix(), 10)}, // not included
	}
	data, err := get(ctx, gatePaymentsURL+"?"+query.Encode())
	if err != nil {
		return nil, fmt.Errorf("fetch gate payments: %w", err)
	}
	return parseGatePayments(data)
}

func parseGatePayments(data []byte) ([]Payment, error) {
	var items []gatePayment
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("parse gate payments: %w", err)
	}

	var payments []Payment
	for _, item := range items {
		payments = append(payments, Payment{PaidAt: time.Unix(item.Time, 0), Rate: item.Rate})
	}
	return payments, nil
}
