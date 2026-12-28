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
	"github.com/dev-dwr/fundingscope/internal/prices"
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

// fakePrices is a PriceReader that remembers which contract it was asked for.
type fakePrices struct {
	err      error
	contract string // empty when it was never called
}

func (f *fakePrices) Prices(_ context.Context, contract string, _ history.Period) (prices.Prices, error) {
	f.contract = contract
	return prices.Prices{StartPrice: 100}, f.err
}

// pepeRates knows only PEPE, which Hyperliquid calls kPEPE.
var pepeRates = fakeRates{snapshot: collector.Snapshot{
	UpdatedAt: time.Now(),
	Rows:      []collector.Row{{Coin: "PEPE", Contract: "kPEPE"}},
}}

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
	New(rates, fakeHistory{}, &fakePrices{}, fakePage).ServeHTTP(response, request)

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
	New(fakeRates{}, fakeHistory{}, &fakePrices{}, fakePage).ServeHTTP(response, request)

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
	New(fakeRates{}, fakeHistory{}, &fakePrices{}, fakePage).ServeHTTP(response, request)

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
	New(fakeRates{}, fakeHistory{}, &fakePrices{}, fakePage).ServeHTTP(response, request)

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
	New(fakeRates{}, past, &fakePrices{}, fakePage).ServeHTTP(response, request)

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
	New(fakeRates{}, fakeHistory{}, &fakePrices{}, fakePage).ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), "Fundingscope") {
		t.Errorf("got %q, want the web page", response.Body.String())
	}
}

func TestPrices(t *testing.T) {
	// Arrange
	daily := &fakePrices{}
	request := httptest.NewRequest(http.MethodGet, "/api/prices?coin=PEPE&period=month", nil)
	response := httptest.NewRecorder()

	// Act
	New(pepeRates, fakeHistory{}, daily, fakePage).ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusOK)
	}
	if daily.contract != "kPEPE" {
		t.Errorf("got contract %q, want kPEPE", daily.contract)
	}
	var got prices.Prices
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if got.StartPrice != 100 {
		t.Errorf("got start price %v, want 100", got.StartPrice)
	}
}

func TestPrices_RejectsBadRequests(t *testing.T) {
	tests := []struct {
		name  string
		rates fakeRates
		query string
		want  int
	}{
		{"unknown coin", pepeRates, "coin=NOPE&period=month", http.StatusBadRequest},
		{"no coin", pepeRates, "period=month", http.StatusBadRequest},
		{"period without a simulation", pepeRates, "coin=PEPE&period=day", http.StatusBadRequest},
		{"unknown period", pepeRates, "coin=PEPE&period=year", http.StatusBadRequest},
		{"coins are still loading", fakeRates{}, "coin=PEPE&period=month", http.StatusServiceUnavailable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Arrange
			daily := &fakePrices{}
			request := httptest.NewRequest(http.MethodGet, "/api/prices?"+test.query, nil)
			response := httptest.NewRecorder()

			// Act
			New(test.rates, fakeHistory{}, daily, fakePage).ServeHTTP(response, request)

			// Assert
			if response.Code != test.want {
				t.Errorf("got status %d, want %d", response.Code, test.want)
			}
			if daily.contract != "" {
				t.Errorf("prices were loaded for %q, want no call", daily.contract)
			}
		})
	}
}

func TestPrices_ErrorHidesDetails(t *testing.T) {
	// Arrange
	daily := &fakePrices{err: errors.New("secret details")}
	request := httptest.NewRequest(http.MethodGet, "/api/prices?coin=PEPE&period=week", nil)
	response := httptest.NewRecorder()

	// Act
	New(pepeRates, fakeHistory{}, daily, fakePage).ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusBadGateway {
		t.Errorf("got status %d, want %d", response.Code, http.StatusBadGateway)
	}
	if strings.Contains(response.Body.String(), "secret details") {
		t.Errorf("got %q, want no error details", response.Body.String())
	}
}
