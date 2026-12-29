package exchange

import (
	"context"
	"errors"
	"testing"
)

func TestParseBinance_DefaultInterval(t *testing.T) {
	// Arrange
	rates := []byte(`[{"symbol": "BTCUSDT", "lastFundingRate": "0.00008"}]`)
	intervals := []byte(`[]`)
	want := Market{Symbol: "BTC", Contract: "BTCUSDT", HourlyRate: 0.00001}

	// Act
	got, err := parseBinance(rates, intervals, nil)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseBinance_CustomInterval(t *testing.T) {
	// Arrange
	rates := []byte(`[{"symbol": "1000PEPEUSDT", "lastFundingRate": "0.00008"}]`)
	intervals := []byte(`[{"symbol": "1000PEPEUSDT", "fundingIntervalHours": 4}]`)
	want := Market{Symbol: "PEPE", Contract: "1000PEPEUSDT", HourlyRate: 0.00002}

	// Act
	got, err := parseBinance(rates, intervals, nil)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseBinance_SkipsDatedContracts(t *testing.T) {
	// Arrange
	rates := []byte(`[{"symbol": "BTCUSDT_270326", "lastFundingRate": ""}]`)
	intervals := []byte(`[]`)

	// Act
	got, err := parseBinance(rates, intervals, nil)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %+v, want no markets", got)
	}
}

func TestParseBinance_OpenInterest(t *testing.T) {
	// Arrange: 100 coins at 90000 dollars.
	rates := []byte(`[{"symbol": "BTCUSDT", "lastFundingRate": "0.00008", "markPrice": "90000"}]`)
	openInterest := map[string]float64{"BTCUSDT": 100}
	want := Market{Symbol: "BTC", Contract: "BTCUSDT", HourlyRate: 0.00001, MarkPrice: 90000, OpenInterestUSD: 9000000}

	// Act
	got, err := parseBinance(rates, []byte(`[]`), openInterest)

	// Assert
	checkOneMarket(t, got, err, want)
}

func TestParseBinanceOpenInterest(t *testing.T) {
	// Arrange
	data := []byte(`{"symbol": "BTCUSDT", "openInterest": "100.5", "time": 1798479820003}`)

	// Act
	got, err := parseBinanceOpenInterest(data)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 100.5 {
		t.Errorf("got %v, want 100.5", got)
	}
}

func TestParseBinanceOpenInterest_Empty(t *testing.T) {
	// Arrange
	data := []byte(`{"symbol": "BTCUSDT", "openInterest": ""}`)

	// Act
	_, err := parseBinanceOpenInterest(data)

	// Assert: an error, so the old value is not replaced by 0.
	if err == nil {
		t.Error("expected an error, got nil")
	}
}

func TestBinance_KeepsOldOpenInterestAfterError(t *testing.T) {
	// Arrange: the first round works, then Binance goes down.
	binance := NewBinance()
	contracts := []string{"BTCUSDT"}
	working := func(context.Context, string) (float64, error) { return 100, nil }
	broken := func(context.Context, string) (float64, error) { return 0, errors.New("server is down") }
	binance.refreshOpenInterest(context.Background(), contracts, working)

	// Act
	binance.refreshOpenInterest(context.Background(), contracts, broken)

	// Assert
	if got := binance.savedOpenInterest()["BTCUSDT"]; got != 100 {
		t.Errorf("got %v, want the old value 100", got)
	}
}

func TestBinance_StopsAfterThreeErrorsInARow(t *testing.T) {
	// Arrange: B works, so the errors in a row start again at C.
	binance := NewBinance()
	contracts := []string{"A", "B", "C", "D", "E", "F"}
	calls := 0
	load := func(_ context.Context, contract string) (float64, error) {
		calls++
		if contract == "B" {
			return 100, nil
		}
		return 0, errors.New("server is down")
	}

	// Act
	binance.refreshOpenInterest(context.Background(), contracts, load)

	// Assert
	if calls != 5 {
		t.Errorf("got %d calls, want 5", calls)
	}
}
