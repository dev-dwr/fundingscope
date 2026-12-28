package exchange

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStartOpenInterest_FailedCall(t *testing.T) {
	// Arrange: a server that always answers with an error.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	rates := []byte(`{"code": "00000", "data": [
		{"symbol": "BTCUSDT", "fundingRate": "0.00008", "fundingRateInterval": "8"}
	]}`)
	want := Market{Symbol: "BTC", Contract: "BTCUSDT", HourlyRate: 0.00001}

	// Act
	openInterest := <-startOpenInterest(context.Background(), server.URL, parseBitgetOpenInterest)
	got, err := parseBitget(rates, openInterest)

	// Assert: the rate is there, only the open interest is unknown.
	checkOneMarket(t, got, err, want)
}
