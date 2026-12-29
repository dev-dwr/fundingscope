package exchange

import (
	"context"
	"log"
	"strconv"
	"time"
)

// extraTimeout is shorter than the time limit for the rates, so slow open
// interest or prices never cost us the rates.
const extraTimeout = 5 * time.Second

// startExtra loads open interest or prices in the background, so it can run at
// the same time as the rates. The channel gets one map by contract. If the
// call fails, the error is logged and the map is empty.
func startExtra[T any](
	ctx context.Context,
	what string, // for the log
	address string,
	parse func([]byte) (map[string]T, error),
) <-chan map[string]T {
	result := make(chan map[string]T, 1)
	go func() {
		ctx, cancel := context.WithTimeout(ctx, extraTimeout)
		defer cancel()

		loaded, err := loadExtra(ctx, address, parse)
		if err != nil {
			log.Printf("%s not available: %v", what, err)
		}
		result <- loaded
	}()
	return result
}

func loadExtra[T any](
	ctx context.Context,
	address string,
	parse func([]byte) (map[string]T, error),
) (map[string]T, error) {
	data, err := get(ctx, address)
	if err != nil {
		return nil, err
	}
	return parse(data)
}

// numberOrZero reads a number sent as text. Missing or broken text gives 0,
// which means unknown for open interest and prices.
func numberOrZero(text string) float64 {
	number, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0
	}
	return number
}
