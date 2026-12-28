package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dev-dwr/fundingscope/internal/collector"
	"github.com/dev-dwr/fundingscope/internal/exchange"
	"github.com/dev-dwr/fundingscope/internal/server"
	"github.com/dev-dwr/fundingscope/web"
)

const (
	address         = "localhost:8080"
	refreshInterval = 30 * time.Second
	shutdownTimeout = 5 * time.Second
)

var (
	hyperliquid = collector.Source{Name: "Hyperliquid", Fetch: exchange.FetchHyperliquid}

	others = []collector.Source{
		{Name: "Binance", Fetch: exchange.FetchBinance},
		{Name: "Bybit", Fetch: exchange.FetchBybit},
		{Name: "OKX", Fetch: exchange.FetchOKX},
		{Name: "Bitget", Fetch: exchange.FetchBitget},
		{Name: "Gate", Fetch: exchange.FetchGate},
	}
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	page, err := web.Files()
	if err != nil {
		return err
	}
	// ctx is cancelled when you press Ctrl + C or the system stops the app.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cache := collector.NewCache(hyperliquid, others)
	go cache.Run(ctx, refreshInterval)

	srv := &http.Server{
		Addr:              address,
		Handler:           server.New(cache, page),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- srv.ListenAndServe()
	}()
	log.Printf("starting on http://%s", address)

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
