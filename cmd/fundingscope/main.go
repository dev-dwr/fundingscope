package main

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"math"
	"slices"
	"time"

	"github.com/dev-dwr/fundingscope/internal/collector"
	"github.com/dev-dwr/fundingscope/internal/exchange"
	"github.com/dev-dwr/fundingscope/internal/funding"
)

const rowsToShow = 20

var sources = []collector.Source{
	{Name: "Binance", Fetch: exchange.FetchBinance},
	{Name: "Bybit", Fetch: exchange.FetchBybit},
	{Name: "OKX", Fetch: exchange.FetchOKX},
	{Name: "Bitget", Fetch: exchange.FetchBitget},
	{Name: "Gate", Fetch: exchange.FetchGate},
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Every row starts from Hyperliquid, so we can't continue without it.
	markets, err := exchange.FetchHyperliquid(ctx)
	if err != nil {
		return err
	}
	rates := collector.Collect(ctx, sources)

	// Biggest open interest first.
	slices.SortFunc(markets, func(a, b exchange.Market) int {
		return cmp.Compare(b.OpenInterestUSD, a.OpenInterestUSD)
	})

	printHeader()
	for _, m := range markets[:min(rowsToShow, len(markets))] {
		printRow(m, rates)
	}
	return nil
}

func printHeader() {
	fmt.Printf("%-8s %14s %11s", "Market", "HL OI (USD)", "HL")
	for _, source := range sources {
		fmt.Printf(" %10s", source.Name)
	}
	fmt.Printf("   %s\n", "Biggest gap")
}

func printRow(m exchange.Market, rates []map[string]float64) {
	fmt.Printf("%-8s %14.0f %10.5f%%", m.Symbol, m.OpenInterestUSD, m.HourlyRate*100)

	biggestGap := 0.0
	biggestName := ""
	for i, source := range sources {
		rate, found := rates[i][m.Symbol]
		if !found {
			fmt.Printf(" %10s", "-")
			continue
		}
		fmt.Printf(" %9.5f%%", rate*100)

		gap := funding.Gap(rate, m.HourlyRate)
		if math.Abs(gap) > math.Abs(biggestGap) {
			biggestGap = gap
			biggestName = source.Name
		}
	}
	fmt.Printf("   %+.5f%% %s\n", biggestGap*100, biggestName)
}
