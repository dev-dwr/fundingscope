package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

const (
	gateURL = "https://api.gateio.ws/api/v4/futures/usdt/contracts"

	secondsPerHour = 60 * 60
)

type gateContract struct {
	Symbol          string `json:"name"`
	FundingRate     string `json:"funding_rate"`
	IntervalSeconds int    `json:"funding_interval"`
	InDelisting     bool   `json:"in_delisting"`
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
		market, err := newMarket(coin, c.FundingRate, c.IntervalSeconds/secondsPerHour)
		if err != nil {
			log.Printf("skip gate %s: %v", c.Symbol, err)
			continue
		}
		markets = append(markets, market)
	}
	return markets, nil
}
