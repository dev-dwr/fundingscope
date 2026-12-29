package history

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/dev-dwr/fundingscope/internal/exchange"
	"github.com/dev-dwr/fundingscope/internal/match"
	"github.com/dev-dwr/fundingscope/internal/store"
)

func TestSync_LoadsAllPages(t *testing.T) {
	// Arrange: 3 payments with 2 per page, so it needs 2 pages.
	ctx := context.Background()
	db := openTestStore(t)
	syncer := NewSyncer(db, fakeSource("Hyperliquid", "BTC", 3), nil, match.NewChecker())

	// Act
	err := syncer.Sync(ctx)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	totals := allTotals(t, db)
	if len(totals) != 1 || totals[0].Rate != 0.75 {
		t.Errorf("got %+v, want one total of 0.75", totals)
	}
}

func TestSync_SecondRunAsksOnlyForNewPayments(t *testing.T) {
	// Arrange: remember the last time the exchange was asked for.
	ctx := context.Background()
	db := openTestStore(t)
	source := fakeSource("Hyperliquid", "BTC", 3)
	load := source.Payments
	var asked time.Time
	source.Payments = func(ctx context.Context, contract string, after time.Time) ([]exchange.Payment, error) {
		asked = after
		return load(ctx, contract, after)
	}
	syncer := NewSyncer(db, source, nil, match.NewChecker())
	if err := syncer.Sync(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	newest, err := db.LatestPaidAt(ctx, "Hyperliquid", "BTC")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Act
	err = syncer.Sync(ctx)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !asked.Equal(newest) {
		t.Errorf("asked for payments after %v, want %v", asked, newest)
	}
}

func TestSync_SkipsCoinsNotOnHyperliquid(t *testing.T) {
	// Arrange
	db := openTestStore(t)
	hyperliquid := fakeSource("Hyperliquid", "BTC", 1)
	binance := fakeSource("Binance", "DOGE", 1)
	syncer := NewSyncer(db, hyperliquid, []Source{binance}, match.NewChecker())

	// Act
	err := syncer.Sync(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	totals := allTotals(t, db)
	if len(totals) != 1 || totals[0].Coin != "BTC" {
		t.Errorf("got %+v, want only BTC", totals)
	}
}

func TestSync_NewestFirst(t *testing.T) {
	// Arrange
	db := openTestStore(t)
	syncer := NewSyncer(db, fakeNewestFirst(), nil, match.NewChecker())

	// Act
	err := syncer.Sync(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	totals := allTotals(t, db)
	if len(totals) != 1 || totals[0].Rate != 0.75 {
		t.Errorf("got %+v, want one total of 0.75", totals)
	}
}

func TestSync_NewestFirst_SavesNothingWhenAPageFails(t *testing.T) {
	// Arrange: the first page works, the second one fails.
	db := openTestStore(t)
	source := fakeNewestFirst()
	load := source.OlderPayments
	source.OlderPayments = func(ctx context.Context, contract string, cursor exchange.Cursor) ([]exchange.Payment, error) {
		if cursor.Page == 2 {
			return nil, errors.New("server is down")
		}
		return load(ctx, contract, cursor)
	}
	syncer := NewSyncer(db, source, nil, match.NewChecker())

	// Act
	err := syncer.Sync(context.Background())

	// Assert: a half saved coin would hide a hole in the older payments.
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if totals := allTotals(t, db); len(totals) != 0 {
		t.Errorf("got %+v, want nothing saved", totals)
	}
}

func TestStart_NoWrongMatchIsUsedOrSaved(t *testing.T) {
	// Arrange: PURR is a stock on Binance, BTC is the same coin. The database
	// still has old payments of both, from before this check existed.
	ctx := context.Background()
	db := openTestStore(t)
	_, end := TimeRange(Week, time.Now())
	old := end.Add(-24 * time.Hour)
	var saved []store.Payment
	for _, name := range []string{"Hyperliquid", "Binance"} {
		for _, coin := range []string{"BTC", "PURR"} {
			saved = append(saved, store.Payment{Exchange: name, Coin: coin, PaidAt: old, Rate: 0.25})
		}
	}
	if err := db.Save(ctx, saved); err != nil {
		t.Fatalf("save test payments: %v", err)
	}

	hyperliquid := pricedSource("Hyperliquid", map[string]float64{"BTC": 48000, "PURR": 0.05}, nil)
	var asked []string
	binance := pricedSource("Binance", map[string]float64{"BTC": 48010, "PURR": 6}, &asked)
	matches := match.NewChecker()
	syncer := NewSyncer(db, hyperliquid, []Source{binance}, matches)
	reader := NewReader(db, hyperliquid, []Source{binance}, matches)

	// Act: one visitor comes before the first price check, one after it.
	before, beforeErr := reader.Summary(ctx, Week)
	syncErr := syncer.Sync(ctx)
	after, afterErr := reader.Summary(ctx, Week)

	// Assert
	if err := errors.Join(beforeErr, syncErr, afterErr); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if before.PricesChecked || !after.PricesChecked {
		t.Errorf("prices checked: got %v and then %v, want false and then true",
			before.PricesChecked, after.PricesChecked)
	}
	for _, row := range before.Rows {
		if len(row.Quotes) != 0 {
			t.Errorf("before the check: got %+v, want no quotes", row)
		}
	}
	if len(asked) != 1 || asked[0] != "BTC" {
		t.Errorf("loaded payments of %v, want only BTC", asked)
	}
	if len(after.Rows) != 2 {
		t.Fatalf("got %d rows, want BTC and PURR", len(after.Rows))
	}
	if _, found := after.Rows[0].Quotes["Binance"]; !found {
		t.Error("BTC must be there right after the check, not the result from memory")
	}
	if _, found := after.Rows[1].Quotes["Binance"]; found {
		t.Error("the old PURR payments must be ignored")
	}
	if got := len(allTotals(t, db)); got != 4 {
		t.Errorf("got %d saved totals, want all 4, nothing deleted", got)
	}
}

func TestSync_LoadsStocksAndCommoditiesFirst(t *testing.T) {
	// Arrange: both exchanges send the coin first.
	var asked, askedBinance []string
	hyperliquid := pricedSource("Hyperliquid", nil, &asked)
	binance := pricedSource("Binance", nil, &askedBinance)
	markets := func(context.Context) ([]exchange.Market, error) {
		return []exchange.Market{
			{Symbol: "BTC", Contract: "BTC", MarkPrice: 48000},
			{Symbol: "xyz:GOLD", Contract: "gold", MarkPrice: 3600},
		}, nil
	}
	hyperliquid.Markets, binance.Markets = markets, markets
	syncer := NewSyncer(openTestStore(t), hyperliquid, []Source{binance}, match.NewChecker())

	// Act
	err := syncer.Sync(context.Background())

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"gold", "BTC"}
	if !slices.Equal(asked, want) || !slices.Equal(askedBinance, want) {
		t.Errorf("got %v and %v, want %v", asked, askedBinance, want)
	}
}

// pricedSource is an exchange with prices and no new payments. It writes down
// which contracts it was asked for, unless asked is nil.
func pricedSource(name string, prices map[string]float64, asked *[]string) Source {
	return Source{
		Name:     name,
		PageSize: 1,
		Markets: func(context.Context) ([]exchange.Market, error) {
			var markets []exchange.Market
			for coin, price := range prices {
				markets = append(markets, exchange.Market{Symbol: coin, Contract: coin, MarkPrice: price})
			}
			return markets, nil
		},
		Payments: func(_ context.Context, contract string, _ time.Time) ([]exchange.Payment, error) {
			if asked != nil {
				*asked = append(*asked, contract)
			}
			return nil, nil
		},
	}
}

// fakeNewestFirst is an exchange with 3 BTC payments of 0.25 on 2 pages.
func fakeNewestFirst() Source {
	now := time.Now().Truncate(time.Hour)
	pages := [][]exchange.Payment{
		{
			{PaidAt: now.Add(-1 * time.Hour), Rate: 0.25},
			{PaidAt: now.Add(-2 * time.Hour), Rate: 0.25},
		},
		{
			{PaidAt: now.Add(-3 * time.Hour), Rate: 0.25},
		},
	}
	return Source{
		Name: "Newest first",
		Markets: func(context.Context) ([]exchange.Market, error) {
			return []exchange.Market{{Symbol: "BTC", Contract: "BTC"}}, nil
		},
		OlderPayments: func(_ context.Context, _ string, cursor exchange.Cursor) ([]exchange.Payment, error) {
			if cursor.Page > len(pages) {
				return nil, nil
			}
			return pages[cursor.Page-1], nil
		},
	}
}

// fakeSource is an exchange with one coin and hourly payments of 0.25.
func fakeSource(name, coin string, count int) Source {
	start := time.Now().Add(-24 * time.Hour).Truncate(time.Hour)
	var payments []exchange.Payment
	for i := range count {
		payments = append(payments, exchange.Payment{
			PaidAt: start.Add(time.Duration(i) * time.Hour),
			Rate:   0.25,
		})
	}

	const pageSize = 2
	return Source{
		Name:     name,
		PageSize: pageSize,
		Markets: func(context.Context) ([]exchange.Market, error) {
			return []exchange.Market{{Symbol: coin, Contract: coin}}, nil
		},
		Payments: func(_ context.Context, _ string, after time.Time) ([]exchange.Payment, error) {
			var page []exchange.Payment
			for _, p := range payments {
				if p.PaidAt.After(after) && len(page) < pageSize {
					page = append(page, p)
				}
			}
			return page, nil
		},
	}
}

func openTestStore(t *testing.T) *store.Store {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// allTotals returns one total for each coin on each exchange. It adds up the
// days, because the test payments can be on both sides of midnight.
func allTotals(t *testing.T, db *store.Store) []store.DailyTotal {
	t.Helper()
	days, err := db.DailyTotals(context.Background(), time.Time{}, time.Now())
	if err != nil {
		t.Fatalf("load totals: %v", err)
	}
	var totals []store.DailyTotal
	for _, day := range days { // sorted by exchange and coin
		last := len(totals) - 1
		if last >= 0 && totals[last].Exchange == day.Exchange && totals[last].Coin == day.Coin {
			totals[last].Rate += day.Rate
		} else {
			totals = append(totals, day)
		}
	}
	return totals
}
