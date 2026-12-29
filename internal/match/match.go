// Package match finds coins that only share a name. For example, PURR is a
// coin on Hyperliquid and a stock on other exchanges.
package match

import (
	"log"
	"math"
	"sync"

	"github.com/dev-dwr/fundingscope/internal/exchange"
)

// maxDifference is how far a price can be from Hyperliquid's price. It is
// big on purpose, so a coin in a crash is not hidden by mistake.
const maxDifference = 0.35

type contractKey struct {
	exchange string
	contract string
}

type coinKey struct {
	exchange string
	coin     string
}

// Checker remembers which markets are a different asset. The live rates and
// the history share one Checker.
type Checker struct {
	mu      sync.RWMutex         // protects everything below
	checked map[string]bool      // exchanges with at least one compared price
	wrong   map[contractKey]bool // last decision for each contract
	leftOut map[coinKey]bool     // coins with only wrong contracts
	version int
}

// NewChecker creates a Checker that has not compared any prices yet.
func NewChecker() *Checker {
	return &Checker{
		checked: make(map[string]bool),
		wrong:   make(map[contractKey]bool),
		leftOut: make(map[coinKey]bool),
	}
}

// Filter compares the prices of one exchange with Hyperliquid and returns the
// markets without the wrong matches. A market with a missing price keeps its
// last decision, or stays if there is none. Nothing is returned until the
// exchange has sent at least one price that can be compared.
func (c *Checker) Filter(name string, hyperliquid, markets []exchange.Market) []exchange.Market {
	prices := make(map[string]float64)
	for _, m := range hyperliquid {
		prices[m.Symbol] = m.MarkPrice
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	first := !c.checked[name] // no price of this exchange was compared before
	var kept []exchange.Market
	leftOut := make(map[string]bool) // every coin seen now, true if all its contracts are wrong
	for _, m := range markets {
		price, found := prices[m.Symbol]
		if !found {
			kept = append(kept, m) // not on Hyperliquid, so never compared
			continue
		}

		key := contractKey{name, m.Contract}
		if price > 0 && m.MarkPrice > 0 {
			c.decide(key, m, price, first)
		}
		wrong := c.wrong[key]
		if !wrong {
			kept = append(kept, m)
		}
		before, seen := leftOut[m.Symbol]
		leftOut[m.Symbol] = wrong && (before || !seen)
	}

	for coin, out := range leftOut {
		key := coinKey{name, coin}
		if c.leftOut[key] != out {
			c.leftOut[key] = out
			c.version++
		}
	}
	if !c.checked[name] {
		return nil
	}
	return kept
}

// decide saves the decision for one contract. It writes a log line only when
// the decision changes, because this runs every 30 seconds. The first check of
// an exchange writes nothing, because the same markets are left out after every
// start.
func (c *Checker) decide(key contractKey, m exchange.Market, price float64, first bool) {
	if !c.checked[key.exchange] {
		c.checked[key.exchange] = true
		c.version++
	}

	wrong := math.Abs(m.MarkPrice-price)/price > maxDifference
	if wrong == c.wrong[key] {
		return
	}
	c.wrong[key] = wrong
	if first {
		return
	}
	if wrong {
		log.Printf("%s %s is left out: its %s price is %g, but Hyperliquid's is %g",
			key.exchange, key.contract, m.Symbol, m.MarkPrice, price)
	} else {
		log.Printf("%s %s is compared again: its %s price is close to Hyperliquid's",
			key.exchange, key.contract, m.Symbol)
	}
}

// Allowed says if saved payments of a coin can be compared with Hyperliquid.
// It is false until the prices of the exchange were compared once.
func (c *Checker) Allowed(name, coin string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.checked[name] && !c.leftOut[coinKey{name, coin}]
}

// Checked says if the prices of an exchange were compared at least once.
func (c *Checker) Checked(name string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.checked[name]
}

// Version changes when an answer of Allowed can change. It is 0 before the
// first price check.
func (c *Checker) Version() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.version
}
