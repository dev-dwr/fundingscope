package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	binanceRatesURL     = "https://fapi.binance.com/fapi/v1/premiumIndex"
	binanceIntervalsURL = "https://fapi.binance.com/fapi/v1/fundingInfo"
	binancePaymentsURL  = "https://fapi.binance.com/fapi/v1/fundingRate"

	// binanceDefaultHours is used for coins missing from fundingInfo.
	binanceDefaultHours = 8

	// BinancePageSize is the most payments one call returns.
	BinancePageSize = 1000
)

// Binance loads the markets and remembers the open interest, which is loaded
// separately by RunOpenInterest.
type Binance struct {
	mu           sync.RWMutex       // protects openInterest
	openInterest map[string]float64 // coins by contract
}

// NewBinance creates a Binance with no open interest yet. Call
// RunOpenInterest to fill it.
func NewBinance() *Binance {
	return &Binance{openInterest: make(map[string]float64)}
}

type binanceRate struct {
	Symbol      string `json:"symbol"`
	FundingRate string `json:"lastFundingRate"`
	MarkPrice   string `json:"markPrice"`
}

type binanceInterval struct {
	Symbol string `json:"symbol"`
	Hours  int    `json:"fundingIntervalHours"`
}

type binancePayment struct {
	Rate float64 `json:"fundingRate,string"`
	Time int64   `json:"fundingTime"` // milliseconds
}

// Fetch returns the current USDT markets from Binance. Open interest comes
// from memory and is unknown until RunOpenInterest has loaded it.
func (b *Binance) Fetch(ctx context.Context) ([]Market, error) {
	rates, err := get(ctx, binanceRatesURL)
	if err != nil {
		return nil, fmt.Errorf("fetch binance rates: %w", err)
	}
	intervals, err := get(ctx, binanceIntervalsURL)
	if err != nil {
		return nil, fmt.Errorf("fetch binance intervals: %w", err)
	}
	return parseBinance(rates, intervals, b.savedOpenInterest())
}

// FetchBinancePayments returns one page of payments made after the given
// time, oldest first.
func FetchBinancePayments(ctx context.Context, contract string, after time.Time) ([]Payment, error) {
	address := fmt.Sprintf("%s?symbol=%s&startTime=%d&limit=%d",
		binancePaymentsURL,
		url.QueryEscape(contract),
		after.Add(time.Second).UnixMilli(),
		BinancePageSize,
	)
	data, err := get(ctx, address)
	if err != nil {
		return nil, fmt.Errorf("fetch binance payments: %w", err)
	}
	return parseBinancePayments(data)
}

func parseBinance(ratesData, intervalsData []byte, openInterest map[string]float64) ([]Market, error) {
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
		market, err := newMarket("Binance", coin, r.FundingRate, hours, numberOrZero(r.MarkPrice))
		if err != nil {
			log.Printf("skip binance %s: %v", r.Symbol, err)
			continue
		}
		market.Contract = r.Symbol
		market.OpenInterestUSD = openInterest[r.Symbol] * numberOrZero(r.MarkPrice) // coins to dollars
		markets = append(markets, market)
	}
	return markets, nil
}

func parseBinancePayments(data []byte) ([]Payment, error) {
	var items []binancePayment
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("parse binance payments: %w", err)
	}

	var payments []Payment
	for _, item := range items {
		payments = append(payments, Payment{
			PaidAt: time.Unix(item.Time/1000, 0), // milliseconds to seconds
			Rate:   item.Rate,
		})
	}
	return payments, nil
}
