package exchange

import "testing"

func TestBaseCoin(t *testing.T) {
	// Arrange
	names := []string{"PEPE", "kPEPE", "1000PEPE", "1000000PEPE", "PEPE1000"}
	want := "PEPE"

	for _, name := range names {
		// Act
		got := baseCoin(name)

		// Assert
		if got != want {
			t.Errorf("baseCoin(%q) = %q, want %q", name, got, want)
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
