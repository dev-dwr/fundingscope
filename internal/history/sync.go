// Package history keeps the payments database up to date.
package history

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/dev-dwr/fundingscope/internal/exchange"
	"github.com/dev-dwr/fundingscope/internal/match"
	"github.com/dev-dwr/fundingscope/internal/store"
)

const (
	// firstLoad is how far back we go for a coin with no saved payments.
	firstLoad = 90 * 24 * time.Hour

	callTimeout = 15 * time.Second

	// maxFailures stops an exchange after this many failed coins in a row,
	// so we don't keep calling when it is down or blocks us.
	maxFailures = 3
)

// Source is one exchange that can return past payments. Set Payments or
// OlderPayments, depending on the order in which the exchange sends them.
type Source struct {
	Name    string
	Markets func(context.Context) ([]exchange.Market, error)
	Pause   time.Duration // wait before each call, to respect the limits

	// Payments returns a page of payments after a time, oldest first.
	// A page smaller than PageSize means there is nothing more to load.
	Payments func(ctx context.Context, contract string, after time.Time) ([]exchange.Payment, error)
	PageSize int

	// OlderPayments returns a page of payments, newest first. An empty page
	// means there is nothing more to load.
	OlderPayments func(ctx context.Context, contract string, cursor exchange.Cursor) ([]exchange.Payment, error)
}

// Syncer loads missing payments into the database.
type Syncer struct {
	store       *store.Store
	hyperliquid Source
	others      []Source
	matches     *match.Checker
}

// NewSyncer creates a Syncer. Only coins listed on Hyperliquid are loaded, and
// no wrong matches.
func NewSyncer(db *store.Store, hyperliquid Source, others []Source, matches *match.Checker) *Syncer {
	return &Syncer{store: db, hyperliquid: hyperliquid, others: others, matches: matches}
}

// Run syncs right away, and then again after every interval, until ctx is
// cancelled.
func (s *Syncer) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := s.Sync(ctx); err != nil {
			log.Printf("history: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Sync loads all missing payments once. The exchanges run at the same time.
func (s *Syncer) Sync(ctx context.Context) error {
	markets, err := loadMarkets(ctx, s.hyperliquid)
	if err != nil {
		return err
	}
	wanted := make(map[string]bool)
	for _, m := range markets {
		wanted[m.Symbol] = true
	}

	var wg sync.WaitGroup
	wg.Go(func() {
		s.syncSource(ctx, s.hyperliquid, exchange.XYZFirst(markets))
	})
	for _, source := range s.others {
		wg.Go(func() {
			all, err := loadMarkets(ctx, source)
			if err != nil {
				log.Printf("history: %v", err)
				return
			}
			// Decide with these prices before any payment is loaded.
			right := s.matches.Filter(source.Name, markets, all)
			s.syncSource(ctx, source, exchange.XYZFirst(onlyWanted(right, wanted)))
		})
	}
	wg.Wait()
	return nil
}

func (s *Syncer) syncSource(ctx context.Context, source Source, markets []exchange.Market) {
	loaded := 0
	failures := 0
	for _, market := range markets {
		count, err := s.syncCoin(ctx, source, market)
		loaded += count
		if ctx.Err() != nil {
			return // the program is stopping
		}
		if err == nil {
			failures = 0
			continue
		}

		log.Printf("history: %s %s: %v", source.Name, market.Symbol, err)
		failures++
		if failures == maxFailures {
			log.Printf("history: too many errors, %s waits for the next run", source.Name)
			return
		}
	}
	log.Printf("history: %s is done, %d payments loaded", source.Name, loaded)
}

// syncCoin loads everything after the newest saved payment and returns how
// many payments it loaded.
func (s *Syncer) syncCoin(ctx context.Context, source Source, market exchange.Market) (int, error) {
	after, err := s.store.LatestPaidAt(ctx, source.Name, market.Symbol)
	if err != nil {
		return 0, err
	}
	if oldest := time.Now().Add(-firstLoad); after.Before(oldest) {
		after = oldest
	}

	if source.OlderPayments != nil {
		return s.syncNewestFirst(ctx, source, market, after)
	}
	return s.syncOldestFirst(ctx, source, market, after)
}

// syncOldestFirst saves after every page. If it stops halfway, the next run
// continues from the newest saved payment.
func (s *Syncer) syncOldestFirst(ctx context.Context, source Source, market exchange.Market, after time.Time) (int, error) {
	loaded := 0
	for {
		page, err := loadPage(ctx, source.Pause, func(ctx context.Context) ([]exchange.Payment, error) {
			return source.Payments(ctx, market.Contract, after)
		})
		if err != nil {
			return loaded, err
		}
		if err := s.save(ctx, source.Name, market.Symbol, page); err != nil {
			return loaded, err
		}
		loaded += len(page)

		if len(page) < source.PageSize {
			return loaded, nil
		}
		after = page[len(page)-1].PaidAt
	}
}

// syncNewestFirst saves only when all pages are loaded. Saving the newest
// page early would hide a hole in the older payments if we stop halfway.
func (s *Syncer) syncNewestFirst(ctx context.Context, source Source, market exchange.Market, after time.Time) (int, error) {
	payments, err := loadBackTo(ctx, source, market.Contract, after)
	if err != nil {
		return 0, err
	}
	if err := s.save(ctx, source.Name, market.Symbol, payments); err != nil {
		return 0, err
	}
	return len(payments), nil
}

// loadBackTo goes back in time, page by page, until it reaches after.
func loadBackTo(ctx context.Context, source Source, contract string, after time.Time) ([]exchange.Payment, error) {
	var payments []exchange.Payment
	cursor := exchange.Cursor{Before: time.Now(), Page: 1}
	for {
		page, err := loadPage(ctx, source.Pause, func(ctx context.Context) ([]exchange.Payment, error) {
			return source.OlderPayments(ctx, contract, cursor)
		})
		if err != nil {
			return nil, err
		}
		if len(page) == 0 {
			return payments, nil
		}
		for _, p := range page {
			if !p.PaidAt.After(after) {
				return payments, nil
			}
			payments = append(payments, p)
		}

		oldest := page[len(page)-1].PaidAt
		if !oldest.Before(cursor.Before) {
			return nil, errors.New("the exchange sent the same page again")
		}
		cursor.Before = oldest
		cursor.Page++
	}
}

func (s *Syncer) save(ctx context.Context, name, coin string, page []exchange.Payment) error {
	var payments []store.Payment
	for _, p := range page {
		payments = append(payments, store.Payment{
			Exchange: name,
			Coin:     coin,
			PaidAt:   p.PaidAt,
			Rate:     p.Rate,
		})
	}
	return s.store.Save(ctx, payments)
}

func loadMarkets(ctx context.Context, source Source) ([]exchange.Market, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	markets, err := source.Markets(ctx)
	if err != nil {
		return nil, fmt.Errorf("load %s markets: %w", source.Name, err)
	}
	return markets, nil
}

// loadPage waits for the pause and then makes one call with a time limit.
func loadPage(
	ctx context.Context,
	pause time.Duration,
	call func(context.Context) ([]exchange.Payment, error),
) ([]exchange.Payment, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(pause):
	}

	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	return call(ctx)
}

func onlyWanted(markets []exchange.Market, wanted map[string]bool) []exchange.Market {
	var result []exchange.Market
	for _, m := range markets {
		if wanted[m.Symbol] {
			result = append(result, m)
		}
	}
	return result
}
