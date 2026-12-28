package exchange

import (
	"context"
	"log"
	"strconv"
	"time"
)

// openInterestTimeout is shorter than the time limit for the rates, so slow
// open interest never costs us the rates.
const openInterestTimeout = 5 * time.Second

// startOpenInterest loads open interest in the background, so it can run at
// the same time as the rates. The channel gets one map from contract to
// dollars. If the call fails, the error is logged and the map is empty.
func startOpenInterest(
	ctx context.Context,
	address string,
	parse func([]byte) (map[string]float64, error),
) <-chan map[string]float64 {
	result := make(chan map[string]float64, 1)
	go func() {
		ctx, cancel := context.WithTimeout(ctx, openInterestTimeout)
		defer cancel()

		openInterest, err := loadOpenInterest(ctx, address, parse)
		if err != nil {
			log.Printf("open interest is not available: %v", err)
		}
		result <- openInterest
	}()
	return result
}

func loadOpenInterest(
	ctx context.Context,
	address string,
	parse func([]byte) (map[string]float64, error),
) (map[string]float64, error) {
	data, err := get(ctx, address)
	if err != nil {
		return nil, err
	}
	return parse(data)
}

// numberOrZero reads a number sent as text. Missing or broken text gives 0,
// which means unknown for open interest.
func numberOrZero(text string) float64 {
	number, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0
	}
	return number
}
