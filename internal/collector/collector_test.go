package collector

import (
	"context"
	"errors"
	"testing"

	"github.com/dev-dwr/fundingscope/internal/exchange"
)

func TestCollect_OneSourceFails(t *testing.T) {
	// Arrange
	broken := Source{Name: "Broken", Fetch: func(context.Context) ([]exchange.Market, error) {
		return nil, errors.New("server is down")
	}}
	working := Source{Name: "Working", Fetch: func(context.Context) ([]exchange.Market, error) {
		return []exchange.Market{{Symbol: "BTC", HourlyRate: 0.00001}}, nil
	}}

	// Act
	got := Collect(context.Background(), []Source{broken, working})

	// Assert
	if len(got[0]) != 0 {
		t.Errorf("broken source: got %v, want no rates", got[0])
	}
	if len(got[1]) != 1 || got[1][0].HourlyRate != 0.00001 {
		t.Errorf("working source: got %v, want BTC at 0.00001", got[1])
	}
}
