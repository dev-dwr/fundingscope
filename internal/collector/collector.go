// Package collector loads funding rates from many exchanges at once.
package collector

import (
	"context"
	"log"
	"sync"

	"github.com/dev-dwr/fundingscope/internal/exchange"
)

// Source is one exchange and the function that loads its markets.
type Source struct {
	Name  string
	Fetch func(context.Context) ([]exchange.Market, error)
}

// Collect calls all sources at the same time. The result has the same order
// as sources, and each item maps a coin to its market. If a source
// fails, the error is logged and its map is empty.
func Collect(ctx context.Context, sources []Source) []map[string]exchange.Market {
	markets := make([]map[string]exchange.Market, len(sources))

	var wg sync.WaitGroup
	for i, source := range sources {
		wg.Go(func() {
			loaded, err := source.Fetch(ctx)
			if err != nil {
				log.Printf("%s is not available: %v", source.Name, err)
				return
			}
			markets[i] = marketsByCoin(loaded)
		})
	}
	wg.Wait()

	return markets
}

func marketsByCoin(markets []exchange.Market) map[string]exchange.Market {
	byCoin := make(map[string]exchange.Market)
	for _, m := range markets {
		byCoin[m.Symbol] = m
	}
	return byCoin
}
