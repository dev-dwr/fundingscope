package exchange

import (
	"context"
	"errors"
	"testing"
)

const (
	coinsAnswer = `[
		{"universe": [{"name": "BTC"}]},
		[{"funding": "0.0000125", "openInterest": "100", "markPx": "90000"}]
	]`
	xyzAnswer = `[
		{"universe": [{"name": "xyz:GOLD"}, {"name": "xyz:TSLA"}]},
		[
			{"funding": "0.00001", "openInterest": "10", "markPx": "3600"},
			{"funding": "0.00001", "openInterest": "10", "markPx": "400"}
		]
	]`
)

func TestFindXYZ(t *testing.T) {
	tests := []struct {
		exchange string
		name     string
		want     string // empty means no match
	}{
		{"Binance", "XAU", "xyz:GOLD"},
		{"Bybit", "XAG", "xyz:SILVER"},
		{"Gate", "SKHYNIX", "xyz:SKHX"},
		{"Bitget", "NVDA", "xyz:NVDA"},
		{"Binance", "ANT", "xyz:ANT"},
		{"OKX", "ANTHROPIC", "xyz:ANT"},
		{"OKX", "ANT", ""},
		{"Binance", "ANTHROPIC", ""},
		{"Binance", "GOLD", ""},
		{"Binance", "BTC", ""},
	}
	for _, test := range tests {
		t.Run(test.exchange+" "+test.name, func(t *testing.T) {
			// Arrange is in the table above.

			// Act
			got, found := findXYZ(test.exchange, test.name)

			// Assert
			if got != test.want || found != (test.want != "") {
				t.Errorf("got %q, %v, want %q", got, found, test.want)
			}
		})
	}
}

func TestParseOKX_UsesTheXYZName(t *testing.T) {
	// Arrange
	data := []byte(`{"code": "0", "data": [{
		"instId": "ANTHROPIC-USDT-SWAP", "fundingRate": "0.0008",
		"fundingTime": "1700000000000", "nextFundingTime": "1700028800000"
	}]}`)
	prices := map[string]float64{"ANTHROPIC-USDT-SWAP": 155}
	want := Market{Symbol: "xyz:ANT", Contract: "ANTHROPIC-USDT-SWAP", HourlyRate: 0.0001, MarkPrice: 155}

	// Act
	got, err := parseOKX(data, nil, prices)

	// Assert
	checkOneMarket(t, got, err, want)
}

func TestHyperliquid_LoadsOnlyFollowedXYZMarketsFirst(t *testing.T) {
	// Arrange: we don't follow xyz:TSLA.
	hyperliquid := &Hyperliquid{post: answers(xyzAnswer, nil)}

	// Act
	got, err := hyperliquid.Fetch(context.Background())

	// Assert
	checkSymbols(t, got, err, "xyz:GOLD", "BTC")
}

func TestHyperliquid_KeepsLastGoodXYZMarkets(t *testing.T) {
	tests := []struct {
		name   string
		answer string
		err    error
	}{
		{name: "the call fails", err: errors.New("server is down")},
		{name: "the answer is empty", answer: `[{"universe": []}, []]`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Arrange: the first load works.
			hyperliquid := &Hyperliquid{post: answers(xyzAnswer, nil)}
			if _, err := hyperliquid.Fetch(context.Background()); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			hyperliquid.post = answers(test.answer, test.err)

			// Act
			got, err := hyperliquid.Fetch(context.Background())

			// Assert
			checkSymbols(t, got, err, "xyz:GOLD", "BTC")
			if got[0].MarkPrice != 3600 || got[0].OpenInterestUSD != 36000 {
				t.Errorf("got %+v, want the last good values", got[0])
			}
			if !got[0].PriceIsOld || got[1].PriceIsOld {
				t.Errorf("got %+v, want an old price only for xyz:GOLD", got)
			}
		})
	}
}

func TestHyperliquid_LoadsCoinsWhenXYZNeverWorked(t *testing.T) {
	// Arrange
	hyperliquid := &Hyperliquid{post: answers("", errors.New("server is down"))}

	// Act
	got, err := hyperliquid.Fetch(context.Background())

	// Assert
	checkSymbols(t, got, err, "BTC")
}

// answers is a fake Hyperliquid. The coins always work.
func answers(xyz string, xyzErr error) func(context.Context, map[string]any) ([]byte, error) {
	return func(_ context.Context, request map[string]any) ([]byte, error) {
		if request["dex"] == "xyz" {
			return []byte(xyz), xyzErr
		}
		return []byte(coinsAnswer), nil
	}
}

func checkSymbols(t *testing.T, got []Market, err error, want ...string) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v, want %v", got, want)
	}
	for i, m := range got {
		if m.Symbol != want[i] {
			t.Errorf("got %s at %d, want %s", m.Symbol, i, want[i])
		}
	}
}
