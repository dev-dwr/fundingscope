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
)

// SnapshotReader gives the latest funding rates.
type SnapshotReader interface {
	Snapshot() collector.Snapshot
}

// HistoryReader gives the funding that was paid in the last full days.
type HistoryReader interface {
	Summary(ctx context.Context, days int) (history.Summary, error)
}

// New returns a handler with the API and the web page.
func New(rates SnapshotReader, past HistoryReader, page fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/funding", handleFunding(rates))
	mux.HandleFunc("GET /api/history", handleHistory(past))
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
		var days int
		switch r.URL.Query().Get("days") {
		case "7":
			days = 7
		case "30":
			days = 30
		default:
			http.Error(w, "days must be 7 or 30", http.StatusBadRequest)
			return
		}

		summary, err := past.Summary(r.Context(), days)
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
