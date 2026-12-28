package main

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dev-dwr/fundingscope/internal/backtest"
)

func TestLoadBigPairs_ChecksBothSides(t *testing.T) {
	// Arrange: ETH is too small on Hyperliquid, and BTC on Gate is unknown.
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"rows": [
			{"coin": "BTC", "openInterestUsd": 500, "quotes": {
				"Binance": {"openInterestUsd": 200}, "Bybit": {"openInterestUsd": 50}, "Gate": {}}},
			{"coin": "ETH", "openInterestUsd": 50, "quotes": {"Binance": {"openInterestUsd": 200}}}
		]}`)
	}))
	defer app.Close()

	// Act
	got, err := loadBigPairs(context.Background(), app.URL, 100)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := map[backtest.Pair]bool{{Coin: "BTC", Exchange: "Binance"}: true}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestLoadBigPairs_AppNotRunning(t *testing.T) {
	// Arrange: a server that is already closed.
	app := httptest.NewServer(http.NotFoundHandler())
	app.Close()

	// Act
	_, err := loadBigPairs(context.Background(), app.URL, 100)

	// Assert
	if err == nil {
		t.Error("got no error, want one that says the app is not running")
	}
}
