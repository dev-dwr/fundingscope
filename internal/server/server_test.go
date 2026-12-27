package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dev-dwr/fundingscope/internal/collector"
)

// fakeRates is a SnapshotReader that always returns the same snapshot.
type fakeRates struct {
	snapshot collector.Snapshot
}

func (f fakeRates) Snapshot() collector.Snapshot {
	return f.snapshot
}

func TestFunding(t *testing.T) {
	// Arrange
	rates := fakeRates{snapshot: collector.Snapshot{
		UpdatedAt: time.Now(),
		Rows:      []collector.Row{{Coin: "BTC", Hyperliquid: 0.25}},
	}}
	request := httptest.NewRequest(http.MethodGet, "/api/funding", nil)
	response := httptest.NewRecorder()

	// Act
	New(rates).ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusOK)
	}
	var got collector.Snapshot
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if len(got.Rows) != 1 || got.Rows[0].Coin != "BTC" {
		t.Errorf("got %+v, want only BTC", got.Rows)
	}
}

func TestFunding_StillLoading(t *testing.T) {
	// Arrange: an empty snapshot means nothing has loaded yet.
	request := httptest.NewRequest(http.MethodGet, "/api/funding", nil)
	response := httptest.NewRecorder()

	// Act
	New(fakeRates{}).ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusServiceUnavailable {
		t.Errorf("got status %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}
