// Package server serves the funding rates over HTTP.
package server

import (
	"encoding/json"
	"io/fs"
	"log"
	"net/http"

	"github.com/dev-dwr/fundingscope/internal/collector"
)

// SnapshotReader gives the latest funding rates.
type SnapshotReader interface {
	Snapshot() collector.Snapshot
}

// New returns a handler with the API and the web page.
func New(rates SnapshotReader, page fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/funding", handleFunding(rates))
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
