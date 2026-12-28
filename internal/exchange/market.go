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
	Symbol          string  // base coin, for example BTC or PEPE
	Contract        string  // the exchange's own name, for example 1000PEPEUSDT
	HourlyRate      float64 // fraction: 0.0001 means 0.01%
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

// newMarket builds a Market from a rate that covers the given hours.
func newMarket(coin, rateText string, hours int) (Market, error) {
	rate, err := strconv.ParseFloat(rateText, 64)
	if err != nil {
		return Market{}, fmt.Errorf("parse rate: %w", err)
	}
	hourly, err := funding.HourlyRate(rate, hours)
	if err != nil {
		return Market{}, err
	}
	return Market{Symbol: baseCoin(coin), HourlyRate: hourly}, nil
}

// baseCoin removes the unit size from a coin name, so that kPEPE,
// 1000PEPE and PEPE1000 all become PEPE. Funding is a percentage,
// so the unit size does not change the rate.
func baseCoin(name string) string {
	name = strings.TrimPrefix(name, "k")
	for _, unit := range []string{"1000000", "10000", "1000"} {
		if coin, found := strings.CutPrefix(name, unit); found {
			return coin
		}
	}
	return strings.TrimSuffix(name, "1000")
}
