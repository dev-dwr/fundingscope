// Package server serves the funding rates over HTTP.
package server

import (
	"context"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"

	"github.com/dev-dwr/fundingscope/internal/collector"
	"github.com/dev-dwr/fundingscope/internal/history"
	"github.com/dev-dwr/fundingscope/internal/prices"
)

// SnapshotReader gives the latest funding rates.
type SnapshotReader interface {
	Snapshot() collector.Snapshot
}

// HistoryReader gives the funding that was paid in a period.
type HistoryReader interface {
	Summary(ctx context.Context, period history.Period) (history.Summary, error)
}

// PriceReader gives the daily prices of a Hyperliquid contract.
type PriceReader interface {
	Prices(ctx context.Context, contract string, period history.Period) (prices.Prices, error)
}

// New returns a handler with the API and the web page.
func New(rates SnapshotReader, past HistoryReader, daily PriceReader, page fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/funding", handleFunding(rates))
	mux.HandleFunc("GET /api/history", handleHistory(past))
	mux.HandleFunc("GET /api/prices", handlePrices(rates, daily))
	mux.Handle("GET /", http.FileServerFS(page))
	return mux
}

func handleFunding(rates SnapshotReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		snapshot := rates.Snapshot()
		if snapshot.UpdatedAt.IsZero() {
			http.Error(w, "rates are still loading", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(snapshot); err != nil {
			log.Printf("write funding response: %v", err)
		}
	}
}

func handleHistory(past HistoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		period := history.Period(r.URL.Query().Get("period"))
		if !period.Valid() {
			http.Error(w, "period must be 8h, day, week, month or 3months", http.StatusBadRequest)
			return
		}

		summary, err := past.Summary(r.Context(), period)
		if err != nil {
			log.Printf("read history: %v", err)
			http.Error(w, "could not load the history", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(summary); err != nil {
			log.Printf("write history response: %v", err)
		}
	}
}

func handlePrices(rates SnapshotReader, daily PriceReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		period := history.Period(r.URL.Query().Get("period"))
		switch period {
		case history.Week, history.Month, history.ThreeMonths:
		default:
			http.Error(w, "period must be week, month or 3months", http.StatusBadRequest)
			return
		}

		snapshot := rates.Snapshot()
		if snapshot.UpdatedAt.IsZero() {
			http.Error(w, "rates are still loading", http.StatusServiceUnavailable)
			return
		}
		contract, ok := findContract(snapshot, r.URL.Query().Get("coin"))
		if !ok {
			http.Error(w, "unknown coin", http.StatusBadRequest)
			return
		}

		result, err := daily.Prices(r.Context(), contract, period)
		if r.Context().Err() != nil {
			return // the visitor closed the panel
		}
		if err != nil {
			log.Printf("read prices: %v", err)
			http.Error(w, "could not load the prices", http.StatusBadGateway)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(result); err != nil {
			log.Printf("write prices response: %v", err)
		}
	}
}

// findContract returns Hyperliquid's own name of a coin that we know.
func findContract(snapshot collector.Snapshot, coin string) (string, bool) {
	for _, row := range snapshot.Rows {
		if row.Coin == coin {
			return row.Contract, true
		}
	}
	return "", false
}
