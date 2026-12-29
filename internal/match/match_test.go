package match

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/dev-dwr/fundingscope/internal/exchange"
)

func TestFilter_LeavesOutPURR(t *testing.T) {
	// Arrange: the coin costs 0.05 dollars, the stock with the same name 6.
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	hyperliquid := []exchange.Market{
		{Symbol: "BTC", Contract: "BTC", MarkPrice: 48000},
		{Symbol: "PURR", Contract: "PURR", MarkPrice: 0.05},
	}
	bybit := []exchange.Market{
		{Symbol: "BTC", Contract: "BTCUSDT", MarkPrice: 48010},
		{Symbol: "PURR", Contract: "PURRUSDT", MarkPrice: 6},
	}
	checker := NewChecker()

	// Act: two rounds, like the live rates do every 30 seconds.
	checker.Filter("Bybit", hyperliquid, bybit)
	got := checker.Filter("Bybit", hyperliquid, bybit)

	// Assert
	if len(got) != 1 || got[0].Symbol != "BTC" {
		t.Errorf("got %+v, want only BTC", got)
	}
	if checker.Allowed("Bybit", "PURR") || !checker.Allowed("Bybit", "BTC") {
		t.Error("the history must ignore PURR and keep BTC")
	}
	if logs.Len() != 0 {
		t.Errorf("got log lines, want none after a start:\n%s", logs.String())
	}
}

func TestFilter_LogsOnlyLaterChanges(t *testing.T) {
	// Arrange: after a start, PURR is left out and BTC is not.
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	hyperliquid := []exchange.Market{
		{Symbol: "BTC", Contract: "BTC", MarkPrice: 48000},
		{Symbol: "PURR", Contract: "PURR", MarkPrice: 0.05},
	}
	checker := NewChecker()
	checker.Filter("Bybit", hyperliquid, []exchange.Market{
		{Symbol: "BTC", Contract: "BTCUSDT", MarkPrice: 48010},
		{Symbol: "PURR", Contract: "PURRUSDT", MarkPrice: 6},
	})

	// Act: both change, and then stay the same for one more round.
	changed := []exchange.Market{
		{Symbol: "BTC", Contract: "BTCUSDT", MarkPrice: 6},
		{Symbol: "PURR", Contract: "PURRUSDT", MarkPrice: 0.05},
	}
	checker.Filter("Bybit", hyperliquid, changed)
	checker.Filter("Bybit", hyperliquid, changed)

	// Assert
	got := logs.String()
	if strings.Count(got, "\n") != 2 ||
		!strings.Contains(got, "BTCUSDT is left out") ||
		!strings.Contains(got, "PURRUSDT is compared again") {
		t.Errorf("want one line for BTC left out and one for PURR back, got:\n%s", got)
	}
}

func TestFilter_MissingPriceChangesNothing(t *testing.T) {
	// Arrange: PURR was left out before. Now its price is missing, and so is
	// the price of ETH, which was never compared.
	hyperliquid := []exchange.Market{
		{Symbol: "BTC", Contract: "BTC", MarkPrice: 48000},
		{Symbol: "ETH", Contract: "ETH", MarkPrice: 1500},
		{Symbol: "PURR", Contract: "PURR", MarkPrice: 0.05},
	}
	checker := NewChecker()
	checker.Filter("Bybit", hyperliquid, []exchange.Market{
		{Symbol: "BTC", Contract: "BTCUSDT", MarkPrice: 48000},
		{Symbol: "PURR", Contract: "PURRUSDT", MarkPrice: 6},
	})

	// Act
	got := checker.Filter("Bybit", hyperliquid, []exchange.Market{
		{Symbol: "BTC", Contract: "BTCUSDT"},
		{Symbol: "ETH", Contract: "ETHUSDT"},
		{Symbol: "PURR", Contract: "PURRUSDT"},
	})

	// Assert
	if len(got) != 2 || got[0].Symbol != "BTC" || got[1].Symbol != "ETH" {
		t.Errorf("got %+v, want BTC and ETH", got)
	}
	if checker.Allowed("Bybit", "PURR") {
		t.Error("PURR must stay left out")
	}
}

func TestFilter_Limit(t *testing.T) {
	// Arrange: the limit is 35%, in both directions.
	tests := []struct {
		name  string
		price float64
		stays bool
	}{
		{"34% lower", 0.66, true},
		{"34% higher", 1.34, true},
		{"36% lower", 0.64, false},
		{"36% higher", 1.36, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			hyperliquid := []exchange.Market{{Symbol: "INIT", Contract: "INIT", MarkPrice: 1}}
			binance := []exchange.Market{{Symbol: "INIT", Contract: "INITUSDT", MarkPrice: test.price}}

			// Act
			got := NewChecker().Filter("Binance", hyperliquid, binance)

			// Assert
			if stays := len(got) == 1; stays != test.stays {
				t.Errorf("stays: got %v, want %v", stays, test.stays)
			}
		})
	}
}

func TestFilter_SameNameTwiceOnOneExchange(t *testing.T) {
	// Arrange: a stock and a coin are both called CAT on one exchange.
	hyperliquid := []exchange.Market{{Symbol: "CAT", Contract: "kCAT", MarkPrice: 0.000001}}
	binance := []exchange.Market{
		{Symbol: "CAT", Contract: "1000CATUSDT", MarkPrice: 0.0000011},
		{Symbol: "CAT", Contract: "CATUSDT", MarkPrice: 589},
	}
	checker := NewChecker()

	// Act
	got := checker.Filter("Binance", hyperliquid, binance)

	// Assert
	if len(got) != 1 || got[0].Contract != "1000CATUSDT" {
		t.Errorf("got %+v, want only 1000CATUSDT", got)
	}
	if !checker.Allowed("Binance", "CAT") {
		t.Error("CAT must stay, because one contract is right")
	}
}

func TestFilter_ChecksThePriceOfStocks(t *testing.T) {
	// Arrange: the name list matched ANT, but the price is far away.
	hyperliquid := []exchange.Market{
		{Symbol: "xyz:ANT", Contract: "xyz:ANT", MarkPrice: 155},
		{Symbol: "xyz:GOLD", Contract: "xyz:GOLD", MarkPrice: 3600},
	}
	binance := []exchange.Market{
		{Symbol: "xyz:ANT", Contract: "ANTUSDT", MarkPrice: 1780},
		{Symbol: "xyz:GOLD", Contract: "XAUUSDT", MarkPrice: 3597},
	}

	// Act
	got := NewChecker().Filter("Binance", hyperliquid, binance)

	// Assert
	if len(got) != 1 || got[0].Symbol != "xyz:GOLD" {
		t.Errorf("got %+v, want only xyz:GOLD", got)
	}
}
