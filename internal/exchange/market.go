package exchange

// Market is one coin on one exchange.
type Market struct {
	Symbol          string
	HourlyRate      float64 
	OpenInterestUSD float64
}