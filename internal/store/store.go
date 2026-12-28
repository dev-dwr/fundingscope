// Package store saves funding payments in a SQLite database.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // adds the "sqlite" driver
)

const schema = `
CREATE TABLE IF NOT EXISTS payments (
	exchange TEXT    NOT NULL,
	coin     TEXT    NOT NULL,
	paid_at  INTEGER NOT NULL,
	rate     REAL    NOT NULL,
	PRIMARY KEY (exchange, coin, paid_at)
) WITHOUT ROWID`

// Payment is one funding payment that really happened.
type Payment struct {
	Exchange string
	Coin     string
	PaidAt   time.Time
	Rate     float64 // fraction for the whole payment, not per hour
}

// Total is the sum of all payments for one coin on one exchange.
type Total struct {
	Exchange    string
	Coin        string
	Rate        float64
	FirstPaidAt time.Time // shows how much history the total covers
}

// DailyTotal is the sum of one day's payments for one coin on one exchange.
type DailyTotal struct {
	Exchange string
	Coin     string
	Day      int64 // UTC days since 1970
	Rate     float64
}

// Store is the payments database.
type Store struct {
	db *sql.DB
}

// Open opens the database file and creates it if it does not exist.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create database folder: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	// SQLite allows one writer at a time, so one connection avoids
	// "database is locked" errors.
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("create payments table: %w", err)
	}
	return &Store{db: db}, nil
}

// OpenReadOnly opens an existing database file that can only be read. Unlike
// Open, it never creates or changes anything. If the app is saving payments
// at the same time, it waits up to 5 seconds.
func OpenReadOnly(path string) (*Store, error) {
	address := url.URL{
		Scheme:   "file",
		OmitHost: true,
		Path:     path,
		RawQuery: "mode=ro&_pragma=busy_timeout(5000)",
	}
	db, err := sql.Open("sqlite", address.String())
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}

	// sql.Open does not touch the file yet, so Ping finds a missing one.
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// Save adds payments and skips those that are already saved.
// It saves all of them or, if something fails, none.
func (s *Store) Save(ctx context.Context, payments []Payment) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start saving payments: %w", err)
	}
	defer tx.Rollback() // does nothing after a successful Commit

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO payments (exchange, coin, paid_at, rate)
		VALUES (?, ?, ?, ?)
		ON CONFLICT DO NOTHING`)
	if err != nil {
		return fmt.Errorf("prepare saving payments: %w", err)
	}
	defer stmt.Close()

	for _, p := range payments {
		if _, err := stmt.ExecContext(ctx, p.Exchange, p.Coin, p.PaidAt.Unix(), p.Rate); err != nil {
			return fmt.Errorf("save %s %s payment: %w", p.Exchange, p.Coin, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("finish saving payments: %w", err)
	}
	return nil
}

// LatestPaidAt returns the time of the newest saved payment.
// It returns the zero time if there is none.
func (s *Store) LatestPaidAt(ctx context.Context, exchange, coin string) (time.Time, error) {
	var latest sql.NullInt64
	err := s.db.QueryRowContext(ctx, `
		SELECT MAX(paid_at) FROM payments
		WHERE exchange = ? AND coin = ?`, exchange, coin).Scan(&latest)
	if err != nil {
		return time.Time{}, fmt.Errorf("find latest %s %s payment: %w", exchange, coin, err)
	}
	if !latest.Valid {
		return time.Time{}, nil
	}
	return time.Unix(latest.Int64, 0), nil
}

// Totals adds up all payments made after the given time, for each coin on
// each exchange.
func (s *Store) Totals(ctx context.Context, after time.Time) ([]Total, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT exchange, coin, SUM(rate), MIN(paid_at) FROM payments
		WHERE paid_at > ?
		GROUP BY exchange, coin`, after.Unix())
	if err != nil {
		return nil, fmt.Errorf("add up payments: %w", err)
	}
	defer rows.Close()

	var totals []Total
	for rows.Next() {
		var total Total
		var firstPaidAt int64
		if err := rows.Scan(&total.Exchange, &total.Coin, &total.Rate, &firstPaidAt); err != nil {
			return nil, fmt.Errorf("read payment total: %w", err)
		}
		total.FirstPaidAt = time.Unix(firstPaidAt, 0)
		totals = append(totals, total)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read payment totals: %w", err)
	}
	return totals, nil
}

// DailyTotals adds up the payments of each UTC day, for each coin on each
// exchange. It includes payments after from, up to and including to.
func (s *Store) DailyTotals(ctx context.Context, from, to time.Time) ([]DailyTotal, error) {
	// A payment at exactly 00:00 belongs to the day that just ended, so we
	// subtract one second before finding the day.
	rows, err := s.db.QueryContext(ctx, `
		SELECT exchange, coin, (paid_at - 1) / 86400 AS day, SUM(rate) FROM payments
		WHERE paid_at > ? AND paid_at <= ?
		GROUP BY exchange, coin, day
		ORDER BY exchange, coin, day`, from.Unix(), to.Unix())
	if err != nil {
		return nil, fmt.Errorf("add up daily payments: %w", err)
	}
	defer rows.Close()

	var totals []DailyTotal
	for rows.Next() {
		var total DailyTotal
		if err := rows.Scan(&total.Exchange, &total.Coin, &total.Day, &total.Rate); err != nil {
			return nil, fmt.Errorf("read daily total: %w", err)
		}
		totals = append(totals, total)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read daily totals: %w", err)
	}
	return totals, nil
}
