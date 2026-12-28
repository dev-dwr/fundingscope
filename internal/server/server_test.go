package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/dev-dwr/fundingscope/internal/collector"
	"github.com/dev-dwr/fundingscope/internal/history"
)

// fakeRates is a SnapshotReader that always returns the same snapshot.
type fakeRates struct {
	snapshot collector.Snapshot
}

func (f fakeRates) Snapshot() collector.Snapshot {
	return f.snapshot
}

// fakeHistory is a HistoryReader with one coin. If err is set, it fails.
type fakeHistory struct {
	err error
}

func (f fakeHistory) Summary(_ context.Context, period history.Period) (history.Summary, error) {
	if f.err != nil {
		return history.Summary{}, f.err
	}
	return history.Summary{Period: period, Rows: []history.Row{{Coin: "BTC"}}}, nil
}

// fakePage is a small web page that lives only in memory.
var fakePage = fstest.MapFS{
	"index.html": {Data: []byte("<h1>Fundingscope</h1>")},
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
	New(rates, fakeHistory{}, fakePage).ServeHTTP(response, request)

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
	New(fakeRates{}, fakeHistory{}, fakePage).ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusServiceUnavailable {
		t.Errorf("got status %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

func TestHistory(t *testing.T) {
	// Arrange
	request := httptest.NewRequest(http.MethodGet, "/api/history?period=week", nil)
	response := httptest.NewRecorder()

	// Act
	New(fakeRates{}, fakeHistory{}, fakePage).ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusOK)
	}
	var got history.Summary
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if got.Period != history.Week || len(got.Rows) != 1 || got.Rows[0].Coin != "BTC" {
		t.Errorf("got %+v, want a week with only BTC", got)
	}
}

func TestHistory_WrongPeriod(t *testing.T) {
	// Arrange
	request := httptest.NewRequest(http.MethodGet, "/api/history?period=year", nil)
	response := httptest.NewRecorder()

	// Act
	New(fakeRates{}, fakeHistory{}, fakePage).ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestHistory_ErrorHidesDetails(t *testing.T) {
	// Arrange
	past := fakeHistory{err: errors.New("secret details")}
	request := httptest.NewRequest(http.MethodGet, "/api/history?period=month", nil)
	response := httptest.NewRecorder()

	// Act
	New(fakeRates{}, past, fakePage).ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusInternalServerError {
		t.Errorf("got status %d, want %d", response.Code, http.StatusInternalServerError)
	}
	if strings.Contains(response.Body.String(), "secret details") {
		t.Errorf("got %q, want no error details", response.Body.String())
	}
}

func TestPage(t *testing.T) {
	// Arrange
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	// Act
	New(fakeRates{}, fakeHistory{}, fakePage).ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), "Fundingscope") {
		t.Errorf("got %q, want the web page", response.Body.String())
	}
}
