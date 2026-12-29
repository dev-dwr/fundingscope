package swing

import (
	"cmp"
	"context"
	"log"
	"slices"
	"sync"
	"time"

	"github.com/dev-dwr/fundingscope/internal/exchange"
)

const (
	day = 24 * time.Hour

	// fullDays is how many finished days we look at. Coins with fewer days
	// stay unknown, so all coins can be compared.
	fullDays = 30

	// pause is the wait before each call. The history sync uses the same
	// request limit, so this is slow on purpose.
	pause = 10 * time.Second

	// retryPause is the wait when the list of coins can't be loaded.
	retryPause = time.Minute

	callTimeout = 15 * time.Second
)

// loadCandles returns the daily candles between two times, oldest first.
type loadCandles func(ctx context.Context, contract string, from, to time.Time) ([]exchange.Candle, error)

// loadMarkets returns all Hyperliquid markets.
type loadMarkets func(context.Context) ([]exchange.Market, error)

// Loader keeps the price swing of each Hyperliquid coin in memory.
type Loader struct {
	mu     sync.RWMutex // protects swings
	swings map[string]Swing
}

// NewLoader creates an empty Loader. Call Run to fill it.
func NewLoader() *Loader {
	return &Loader{swings: make(map[string]Swing)}
}

// Get returns the swing of a contract, for example kPEPE, or nil when it is
// unknown.
func (l *Loader) Get(contract string) *Swing {
	l.mu.RLock()
	defer l.mu.RUnlock()
	swing, ok := l.swings[contract]
	if !ok {
		return nil
	}
	return &swing
}

// Run loads all coins right away, and then again after every interval, until
// ctx is cancelled.
func (l *Loader) Run(ctx context.Context, interval time.Duration, markets loadMarkets) {
	for {
		next := time.Now().Add(interval)
		contracts, err := loadContracts(ctx, markets)
		if err != nil {
			log.Printf("price swing, keeping old values: %v", err)
			next = time.Now().Add(retryPause)
		} else {
			l.refresh(ctx, contracts, pause, exchange.FetchHyperliquidDailyCandles)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
		}
	}
}

// refresh loads one contract after another. A contract that fails keeps its
// old value.
func (l *Loader) refresh(ctx context.Context, contracts []string, pause time.Duration, load loadCandles) {
	for _, contract := range contracts {
		select {
		case <-ctx.Done():
			return
		case <-time.After(pause):
		}

		candles, err := loadLastDays(ctx, contract, load)
		if ctx.Err() != nil {
			return // the program is stopping
		}
		if err != nil {
			log.Printf("price swing %s, keeping the old value: %v", contract, err)
			continue
		}
		if len(candles) < fullDays {
			continue // a new coin
		}
		l.save(contract, Calculate(candles))
	}
}

func (l *Loader) save(contract string, swing Swing) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.swings[contract] = swing
}

func loadLastDays(ctx context.Context, contract string, load loadCandles) ([]exchange.Candle, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	today := time.Now().UTC().Truncate(day)
	return load(ctx, contract, today.Add(-fullDays*day), today)
}

func loadContracts(ctx context.Context, load loadMarkets) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	markets, err := load(ctx)
	if err != nil {
		return nil, err
	}
	return loadOrder(markets), nil
}

// loadOrder returns the contract names. Stocks and commodities come first, then
// the coins, both sorted by open interest.
func loadOrder(markets []exchange.Market) []string {
	sorted := slices.SortedFunc(slices.Values(markets), func(a, b exchange.Market) int {
		return cmp.Compare(b.OpenInterestUSD, a.OpenInterestUSD)
	})
	var contracts []string
	for _, m := range exchange.XYZFirst(sorted) {
		contracts = append(contracts, m.Contract)
	}
	return contracts
}
