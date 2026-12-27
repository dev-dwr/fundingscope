package main

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/dev-dwr/fundingscope/internal/exchange"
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

	// Biggest open interest first.
	slices.SortFunc(markets, func(a, b exchange.Market) int {
		return cmp.Compare(b.OpenInterestUSD, a.OpenInterestUSD)
	})

	fmt.Printf("%-10s %16s %12s\n", "Market", "OI (USD)", "Hourly")
	for _, m := range markets[:min(10, len(markets))] {
		fmt.Printf("%-10s %16.0f %11.5f%%\n", m.Symbol, m.OpenInterestUSD, m.HourlyRate*100)
	}
	return nil
}
