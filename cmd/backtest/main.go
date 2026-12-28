// Command backtest opens one long and one short for each pair, leaves them,
// and shows the funding they earned. It only reads the saved payments.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"text/tabwriter"
	"time"

	"github.com/dev-dwr/fundingscope/internal/backtest"
	"github.com/dev-dwr/fundingscope/internal/collector"
	"github.com/dev-dwr/fundingscope/internal/store"
)

const (
	databasePath    = "data/funding.db"
	fundingURL      = "http://localhost:8080/api/funding"
	hyperliquid     = "Hyperliquid"
	requestTimeout  = 10 * time.Second
	minOpenInterest = 20_000_000 // US dollars, on both sides
	top             = 10
)

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cost := flag.Float64("cost", 0.20, "cost in percent for opening and closing both sides together")
	flag.Parse()
	if *cost < 0 {
		return errors.New("-cost can't be below 0")
	}

	ctx := context.Background()
	allowed, err := loadBigPairs(ctx, fundingURL, minOpenInterest)
	if err != nil {
		return err
	}

	db, err := store.OpenReadOnly(databasePath)
	if err != nil {
		return err
	}
	defer db.Close()

	now := time.Now()
	firstPaidAt, err := firstPayment(ctx, db, now)
	if err != nil {
		return err
	}
	totals, err := db.DailyTotals(ctx, time.Time{}, now)
	if err != nil {
		return err
	}
	first, last := backtest.FullDays(firstPaidAt, now)
	if last <= first {
		return errors.New("not enough payments: the backtest needs at least 2 full days")
	}
	results := backtest.Run(totals, hyperliquid, first, last, allowed, *cost/100)
	if len(results) == 0 {
		return errors.New("no pair has enough open interest and data for all days, the app may still be loading")
	}
	return printResults(os.Stdout, results[:min(top, len(results))])
}

// firstPayment returns the time of the oldest saved Hyperliquid payment, or
// now if there is none.
func firstPayment(ctx context.Context, db *store.Store, now time.Time) (time.Time, error) {
	totals, err := db.Totals(ctx, time.Time{})
	if err != nil {
		return time.Time{}, err
	}
	first := now
	for _, total := range totals {
		if total.Exchange == hyperliquid && total.FirstPaidAt.Before(first) {
			first = total.FirstPaidAt
		}
	}
	return first, nil
}

// loadBigPairs asks the running app for all pairs with enough open interest
// on both sides. Pairs with unknown open interest are left out.
func loadBigPairs(ctx context.Context, address string, minimum float64) (map[backtest.Pair]bool, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("create open interest request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("the backtest needs the running app, start it with \"go run ./cmd/fundingscope\": %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusServiceUnavailable {
		return nil, errors.New("the app is still loading its rates, try again in a few seconds")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("load open interest: got status %d", resp.StatusCode)
	}
	var snapshot collector.Snapshot
	if err := json.NewDecoder(resp.Body).Decode(&snapshot); err != nil {
		return nil, fmt.Errorf("read open interest: %w", err)
	}

	pairs := make(map[backtest.Pair]bool)
	for _, row := range snapshot.Rows {
		if row.OpenInterestUSD < minimum {
			continue
		}
		for exchange, quote := range row.Quotes {
			if quote.OpenInterestUSD >= minimum {
				pairs[backtest.Pair{Coin: row.Coin, Exchange: exchange}] = true
			}
		}
	}
	return pairs, nil
}

// printResults needs at least one result.
func printResults(w io.Writer, results []backtest.Result) error {
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "Pair\tDirection\tFirst half\tSecond half after costs\tDays with a profit")
	sum, profits := 0.0, 0
	for _, r := range results {
		direction := "long HL, short " + r.Exchange
		if !r.LongHyperliquid {
			direction = "short HL, long " + r.Exchange
		}
		fmt.Fprintf(table, "%s/%s\t%s\t%+.3f%%\t%+.3f%%\t%d/%d\n",
			r.Coin, r.Exchange, direction, r.FirstHalf*100, r.SecondHalf*100, r.ProfitDays, r.Days)
		sum += r.SecondHalf
		if r.SecondHalf > 0 {
			profits++
		}
	}
	if err := table.Flush(); err != nil {
		return fmt.Errorf("print results: %w", err)
	}
	_, err := fmt.Fprintf(w, "\nAverage of the second half: %+.3f%%\nPairs with a profit: %d of %d\n",
		sum/float64(len(results))*100, profits, len(results))
	return err
}
