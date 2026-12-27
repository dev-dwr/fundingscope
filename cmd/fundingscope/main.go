package main

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/dev-dwr/fundingscope/internal/exchange"
	"github.com/dev-dwr/fundingscope/internal/funding"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	markets, err := exchange.FetchHyperliquid(ctx)
	if err != nil {
		return err
	}
	binance, err := exchange.FetchBinance(ctx)
	if err != nil {
		return err
	}

	binanceRates := make(map[string]float64)
	for _, m := range binance {
		binanceRates[m.Symbol] = m.HourlyRate
	}

	// Biggest open interest first.
	slices.SortFunc(markets, func(a, b exchange.Market) int {
		return cmp.Compare(b.OpenInterestUSD, a.OpenInterestUSD)
	})

	fmt.Printf("%-10s %16s %12s %12s %12s\n", "Market", "OI (USD)", "Hyperliquid", "Binance", "Gap")
	for _, m := range markets[:min(20, len(markets))] {
		rate, found := binanceRates[m.Symbol]
		if !found {
			fmt.Printf("%-10s %16.0f %11.5f%% %12s %12s\n",
				m.Symbol, m.OpenInterestUSD, m.HourlyRate*100, "-", "-")
			continue
		}
		gap := funding.Gap(rate, m.HourlyRate)
		fmt.Printf("%-10s %16.0f %11.5f%% %11.5f%% %+11.5f%%\n",
			m.Symbol, m.OpenInterestUSD, m.HourlyRate*100, rate*100, gap*100)
	}
	return nil
}
