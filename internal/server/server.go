// Package server serves the funding rates over HTTP.
package server

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/dev-dwr/fundingscope/internal/collector"
)

// SnapshotReader gives the latest funding rates.
type SnapshotReader interface {
	Snapshot() collector.Snapshot
}

// New returns a handler with all routes of the app.
func New(rates SnapshotReader) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/funding", handleFunding(rates))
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
