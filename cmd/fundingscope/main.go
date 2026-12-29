package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dev-dwr/fundingscope/internal/collector"
	"github.com/dev-dwr/fundingscope/internal/exchange"
	"github.com/dev-dwr/fundingscope/internal/history"
	"github.com/dev-dwr/fundingscope/internal/match"
	"github.com/dev-dwr/fundingscope/internal/prices"
	"github.com/dev-dwr/fundingscope/internal/server"
	"github.com/dev-dwr/fundingscope/internal/store"
	"github.com/dev-dwr/fundingscope/internal/swing"
	"github.com/dev-dwr/fundingscope/web"
)

const (
	defaultAddress   = "localhost:8080"
	databasePath     = "data/funding.db"
	refreshInterval  = 30 * time.Second
	historyInterval  = time.Hour
	binanceInterval  = 5 * time.Minute // open interest
	swingInterval    = 6 * time.Hour
	shutdownTimeout  = 5 * time.Second
	newestFirstPause = 300 * time.Millisecond
)

// Live rates.
var (
	binance            = exchange.NewBinance()
	hyperliquidMarkets = exchange.NewHyperliquid()

	hyperliquid = collector.Source{Name: "Hyperliquid", Fetch: hyperliquidMarkets.Fetch}

	others = []collector.Source{
		{Name: "Binance", Fetch: binance.Fetch},
		{Name: "Bybit", Fetch: exchange.FetchBybit},
		{Name: "OKX", Fetch: exchange.FetchOKX},
		{Name: "Bitget", Fetch: exchange.FetchBitget},
		{Name: "Gate", Fetch: exchange.FetchGate},
	}
)

// Past payments. The pauses keep us below the request limits.
var (
	hyperliquidHistory = history.Source{
		Name:     "Hyperliquid",
		Markets:  hyperliquidMarkets.Fetch,
		Payments: exchange.FetchHyperliquidPayments,
		PageSize: exchange.HyperliquidPageSize,
		Pause:    3 * time.Second,
	}

	otherHistory = []history.Source{
		{
			Name:     "Binance",
			Markets:  binance.Fetch,
			Payments: exchange.FetchBinancePayments,
			PageSize: exchange.BinancePageSize,
			Pause:    time.Second,
		},
		{
			Name:          "Bybit",
			Markets:       exchange.FetchBybit,
			OlderPayments: exchange.FetchBybitPayments,
			Pause:         newestFirstPause,
		},
		{
			Name:          "OKX",
			Markets:       exchange.FetchOKX,
			OlderPayments: exchange.FetchOKXPayments,
			Pause:         newestFirstPause,
		},
		{
			Name:          "Bitget",
			Markets:       exchange.FetchBitget,
			OlderPayments: exchange.FetchBitgetPayments,
			Pause:         newestFirstPause,
		},
		{
			Name:          "Gate",
			Markets:       exchange.FetchGate,
			OlderPayments: exchange.FetchGatePayments,
			Pause:         newestFirstPause,
		},
	}
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	address := flag.String("addr", defaultAddress, "address to listen on, \":8080\" means port 8080 on all networks")
	flag.Parse()

	page, err := web.Files()
	if err != nil {
		return err
	}
	db, err := store.Open(databasePath)
	if err != nil {
		return err
	}
	defer db.Close()

	// ctx is cancelled when you press Ctrl + C or the system stops the app.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	swings := swing.NewLoader()
	go swings.Run(ctx, swingInterval, hyperliquidMarkets.Fetch)

	matches := match.NewChecker()

	cache := collector.NewCache(hyperliquid, others, swings, matches)
	go cache.Run(ctx, refreshInterval)
	go binance.RunOpenInterest(ctx, binanceInterval, hyperliquidMarkets)

	syncer := history.NewSyncer(db, hyperliquidHistory, otherHistory, matches)
	go syncer.Run(ctx, historyInterval)

	past := history.NewReader(db, hyperliquidHistory, otherHistory, matches)

	daily := prices.NewReader(exchange.FetchHyperliquidDailyCandles)

	srv := &http.Server{
		Addr:              *address,
		Handler:           server.New(cache, past, daily, page),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- srv.ListenAndServe()
	}()
	log.Printf("listening on %s", *address)

	select {
	case err := <-serverErr:
		return fmt.Errorf("run server: %w", err)
	case <-ctx.Done():
	}

	log.Print("stopping")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
