package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var (
	monday  = time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC)
	tuesday = monday.Add(24 * time.Hour)
)

func TestSave_SkipsDuplicates(t *testing.T) {
	// Arrange
	ctx := context.Background()
	store := openTestStore(t)
	payments := []Payment{{Exchange: "Binance", Coin: "BTC", PaidAt: monday, Rate: 0.25}}

	// Act: save the same payment twice.
	for range 2 {
		if err := store.Save(ctx, payments); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	// Assert
	totals, err := store.DailyTotals(ctx, time.Time{}, tuesday)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(totals) != 1 || totals[0].Rate != 0.25 {
		t.Errorf("got %+v, want one total of 0.25", totals)
	}
}

func TestFirstPaidAt(t *testing.T) {
	// Arrange: the oldest payment of all is on another exchange.
	ctx := context.Background()
	store := openTestStore(t)
	saveBTC(t, store, tuesday, 0.5)
	saveBTC(t, store, monday, 0.25)
	older := Payment{Exchange: "Bybit", Coin: "BTC", PaidAt: monday.Add(-time.Hour), Rate: 0.25}
	if err := store.Save(ctx, []Payment{older}); err != nil {
		t.Fatalf("save test payment: %v", err)
	}

	// Act
	got, err := store.FirstPaidAt(ctx, "Binance")

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Equal(monday) {
		t.Errorf("got %v, want %v", got, monday)
	}
}

func TestFirstPaidAt_NothingSaved(t *testing.T) {
	// Arrange
	store := openTestStore(t)

	// Act
	got, err := store.FirstPaidAt(context.Background(), "Binance")

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.IsZero() {
		t.Errorf("got %v, want the zero time", got)
	}
}

func TestLatestPaidAt(t *testing.T) {
	// Arrange
	ctx := context.Background()
	store := openTestStore(t)
	saveBTC(t, store, monday, 0.25)
	saveBTC(t, store, tuesday, 0.5)

	// Act
	got, err := store.LatestPaidAt(ctx, "Binance", "BTC")

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Equal(tuesday) {
		t.Errorf("got %v, want %v", got, tuesday)
	}
}

func TestLatestPaidAt_NothingSaved(t *testing.T) {
	// Arrange
	store := openTestStore(t)

	// Act
	got, err := store.LatestPaidAt(context.Background(), "Binance", "BTC")

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.IsZero() {
		t.Errorf("got %v, want the zero time", got)
	}
}

func TestDailyTotals_OnlyCountsNewerPayments(t *testing.T) {
	// Arrange
	ctx := context.Background()
	store := openTestStore(t)
	saveBTC(t, store, monday, 0.25)
	saveBTC(t, store, tuesday, 0.5)

	// Act
	got, err := store.DailyTotals(ctx, monday, tuesday)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].Rate != 0.5 {
		t.Errorf("got %+v, want one total of 0.5", got)
	}
}

func TestDailyTotals_MidnightBelongsToTheDayBefore(t *testing.T) {
	// Arrange: payments on Monday at 08:00 and at the next midnight.
	ctx := context.Background()
	store := openTestStore(t)
	midnight := monday.Add(16 * time.Hour)
	saveBTC(t, store, monday, 0.25)
	saveBTC(t, store, midnight, 0.5)

	// Act
	got, err := store.DailyTotals(ctx, midnight.Add(-24*time.Hour), midnight)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := DailyTotal{Exchange: "Binance", Coin: "BTC", Day: monday.Unix() / 86400, Rate: 0.75}
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %+v, want only %+v", got, want)
	}
}

// openTestStore opens a database in a folder that is deleted after the test.
func TestOpenReadOnly_ReadsButDoesNotSave(t *testing.T) {
	// Arrange
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.db")
	writable, err := Open(path)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	saveBTC(t, writable, monday, 0.25)
	writable.Close()

	// Act
	store, err := OpenReadOnly(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer store.Close()
	saveErr := store.Save(ctx, []Payment{{Exchange: "Binance", Coin: "BTC", PaidAt: tuesday, Rate: 0.5}})

	// Assert
	if saveErr == nil {
		t.Error("saving worked, want an error")
	}
	totals, err := store.DailyTotals(ctx, time.Time{}, tuesday)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(totals) != 1 || totals[0].Rate != 0.25 {
		t.Errorf("got %+v, want one total of 0.25", totals)
	}
}

func TestOpenReadOnly_DoesNotCreateAFile(t *testing.T) {
	// Arrange
	path := filepath.Join(t.TempDir(), "missing.db")

	// Act
	_, err := OpenReadOnly(path)

	// Assert
	if err == nil {
		t.Error("got no error, want one for a missing file")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("got %v, want the file to not exist", err)
	}
}

func openTestStore(t *testing.T) *Store {
	t.Helper()
	store, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func saveBTC(t *testing.T, store *Store, paidAt time.Time, rate float64) {
	t.Helper()
	payment := Payment{Exchange: "Binance", Coin: "BTC", PaidAt: paidAt, Rate: rate}
	if err := store.Save(context.Background(), []Payment{payment}); err != nil {
		t.Fatalf("save test payment: %v", err)
	}
}
