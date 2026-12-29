package exchange

import (
	"slices"
	"strings"
)

// xyzPrefix starts the names of all markets on Hyperliquid's xyz dex.
const xyzPrefix = "xyz:"

type xyzMarket struct {
	contract string // on Hyperliquid
	name     string // on the other exchanges
	okxName  string // only when OKX uses another name
}

// xyzMarkets are the stocks and commodities we follow. The names are written
// by hand, because the same name can be a different asset. The price check in
// the match package still applies.
var xyzMarkets = []xyzMarket{
	{contract: "xyz:GOLD", name: "XAU"},
	{contract: "xyz:SILVER", name: "XAG"},
	{contract: "xyz:CL", name: "CL"},
	{contract: "xyz:NVDA", name: "NVDA"},
	{contract: "xyz:GOOGL", name: "GOOGL"},
	{contract: "xyz:MU", name: "MU"},
	{contract: "xyz:SNDK", name: "SNDK"},
	{contract: "xyz:SKHX", name: "SKHYNIX"},
	{contract: "xyz:SPCX", name: "SPCX"},
	{contract: "xyz:ANT", name: "ANT", okxName: "ANTHROPIC"},
}

// findXYZ returns the Hyperliquid name of a stock or commodity on another
// exchange.
func findXYZ(exchange, name string) (contract string, found bool) {
	for _, m := range xyzMarkets {
		want := m.name
		if exchange == "OKX" && m.okxName != "" {
			want = m.okxName
		}
		if name == want {
			return m.contract, true
		}
	}
	return "", false
}

// onlyFollowed leaves out the markets of the xyz dex that we don't follow.
func onlyFollowed(markets []Market) []Market {
	var followed []Market
	for _, m := range markets {
		if slices.ContainsFunc(xyzMarkets, func(x xyzMarket) bool { return x.contract == m.Contract }) {
			followed = append(followed, m)
		}
	}
	return followed
}

// XYZFirst returns the markets with stocks and commodities before the coins.
// Apart from that, the order stays the same.
func XYZFirst(markets []Market) []Market {
	var first, rest []Market
	for _, m := range markets {
		if strings.HasPrefix(m.Symbol, xyzPrefix) {
			first = append(first, m)
		} else {
			rest = append(rest, m)
		}
	}
	return append(first, rest...)
}
