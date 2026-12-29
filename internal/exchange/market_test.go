package exchange

import (
	"errors"
	"math"
	"slices"
	"testing"
)

func TestSplitUnit(t *testing.T) {
	// Arrange
	units := map[string]float64{
		"PEPE":        1,
		"kPEPE":       1000,
		"1000PEPE":    1000,
		"10000PEPE":   10000,
		"1000000PEPE": 1000000,
		"PEPE1000":    1000,
	}

	for name, want := range units {
		// Act
		coin, unit := splitUnit(name)

		// Assert
		if coin != "PEPE" || unit != want {
			t.Errorf("splitUnit(%q) = %q, %v, want PEPE, %v", name, coin, unit, want)
		}
	}
}

func TestMarkPrice_DifferentUnits(t *testing.T) {
	// Arrange: one PEPE costs 0.0000035 dollars. Hyperliquid, Binance and Bybit
	// sell it per 1000, the others per coin.
	hyperliquidData := []byte(`[
		{"universe": [{"name": "kPEPE"}]},
		[{"funding": "0.0000125", "openInterest": "100", "markPx": "0.0035"}]
	]`)
	binanceData := []byte(`[{"symbol": "1000PEPEUSDT", "lastFundingRate": "0.00008", "markPrice": "0.0035"}]`)
	bybitData := []byte(`{"retCode": 0, "result": {"list": [
		{"symbol": "1000PEPEUSDT", "fundingRate": "0.00008", "fundingIntervalHour": "8", "markPrice": "0.0035"}
	]}}`)
	okxData := []byte(`{"code": "0", "data": [
		{"instId": "PEPE-USDT-SWAP", "fundingRate": "0.00005", "fundingTime": "1798416000000", "nextFundingTime": "1798430400000"}
	]}`)
	bitgetData := []byte(`{"code": "00000", "data": [
		{"symbol": "PEPEUSDT", "fundingRate": "0.00008", "fundingRateInterval": "8"}
	]}`)
	gateData := []byte(`[{"name": "PEPE_USDT", "funding_rate": "0.00008", "funding_interval": 28800, "mark_price": "0.0000035"}]`)
	want := 0.0000035

	// Act
	hyperliquid, err1 := parseHyperliquid(hyperliquidData)
	binance, err2 := parseBinance(binanceData, []byte(`[]`), nil)
	bybit, err3 := parseBybit(bybitData)
	okx, err4 := parseOKX(okxData, nil, map[string]float64{"PEPE-USDT-SWAP": want})
	bitget, err5 := parseBitget(bitgetData, map[string]bitgetTicker{"PEPEUSDT": {markPrice: want}})
	gate, err6 := parseGate(gateData)

	// Assert
	if err := errors.Join(err1, err2, err3, err4, err5, err6); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	markets := slices.Concat(hyperliquid, binance, bybit, okx, bitget, gate)
	if len(markets) != 6 {
		t.Fatalf("got %d markets, want 6", len(markets))
	}
	for _, m := range markets {
		if m.Symbol != "PEPE" || math.Abs(m.MarkPrice-want) > 1e-12 {
			t.Errorf("got %+v, want PEPE at %v", m, want)
		}
	}
}

// checkOneMarket fails the test unless got holds exactly the wanted market.
func checkOneMarket(t *testing.T, got []Market, err error, want Market) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %+v, want only %+v", got, want)
	}
}
