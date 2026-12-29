package exchange

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/dev-dwr/fundingscope/internal/funding"
)

// Market is one coin on one exchange.
type Market struct {
	Symbol          string  // common name, for example BTC, PEPE or xyz:GOLD
	Contract        string  // the exchange's own name, for example 1000PEPEUSDT
	HourlyRate      float64 // fraction: 0.0001 means 0.01%
	MarkPrice       float64 // dollars for one base coin, 0 means unknown
	PriceIsOld      bool    // the last update failed, so the values are from an older one
	OpenInterestUSD float64 // one side only, 0 means unknown
}

// Payment is one funding payment that really happened.
type Payment struct {
	PaidAt time.Time // full seconds
	Rate   float64   // fraction for the whole payment, not per hour
}

// Candle is the price of one coin during one day.
type Candle struct {
	Day  time.Time // midnight in UTC, when the day starts
	Open float64
	High float64
	Low  float64
}

// Cursor says where the next page of older payments starts. Each exchange
// uses the field it needs.
type Cursor struct {
	Before time.Time // return only payments made before this time
	Page   int       // page number, starting at 1
}

// newMarket builds a Market from a rate that covers the given hours. The price
// is for one unit, for example 1000 PEPE, and 0 means unknown.
func newMarket(exchange, name, rateText string, hours int, unitPrice float64) (Market, error) {
	rate, err := strconv.ParseFloat(rateText, 64)
	if err != nil {
		return Market{}, fmt.Errorf("parse rate: %w", err)
	}
	hourly, err := funding.HourlyRate(rate, hours)
	if err != nil {
		return Market{}, err
	}
	if contract, found := findXYZ(exchange, name); found {
		return Market{Symbol: contract, HourlyRate: hourly, MarkPrice: unitPrice}, nil
	}
	coin, unit := splitUnit(name)
	return Market{Symbol: coin, HourlyRate: hourly, MarkPrice: unitPrice / unit}, nil
}

// splitUnit splits a coin name into the base coin and the unit size, so that
// kPEPE, 1000PEPE and PEPE1000 all become PEPE and 1000. Funding is a
// percentage, so the unit size does not change the rate, only the price.
func splitUnit(name string) (coin string, unit float64) {
	unit = 1
	if coin, found := strings.CutPrefix(name, "k"); found {
		name, unit = coin, 1000
	}
	for _, prefix := range []struct {
		text string
		size float64
	}{{"1000000", 1000000}, {"10000", 10000}, {"1000", 1000}} {
		if coin, found := strings.CutPrefix(name, prefix.text); found {
			return coin, unit * prefix.size
		}
	}
	if coin, found := strings.CutSuffix(name, "1000"); found {
		return coin, unit * 1000
	}
	return name, unit
}
