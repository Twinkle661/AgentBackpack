// Package wallet stores currency balances as integer minor units.
//
// Amounts cross the package boundary as major-unit strings (see package
// money). Balances may be negative. A balance that reaches zero is
// removed. Every change runs in one transaction together with its log
// entry; log deltas are signed minor-unit changes.
package wallet

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/Twinkle661/AgentBackpack/internal/apperr"
	"github.com/Twinkle661/AgentBackpack/internal/money"
)

// Schema is the wallet migration history (see store.Module).
// Append new steps; never edit existing ones.
var Schema = [][]string{
	// 1: initial schema (IF NOT EXISTS adopts databases from before migrations).
	{
		`CREATE TABLE IF NOT EXISTS wallet (
			currency TEXT PRIMARY KEY NOT NULL,
			amount   INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS wallet_log (
			id       INTEGER PRIMARY KEY AUTOINCREMENT,
			time     TEXT NOT NULL,
			currency TEXT,
			action   TEXT NOT NULL,
			delta    INTEGER,
			note     TEXT
		)`,
	},
	// 2: make wallet STRICT with upper-case codes; merges rows that differed
	// only in case (older versions did not normalise codes).
	{
		`CREATE TABLE wallet_v2 (
			currency TEXT PRIMARY KEY NOT NULL
				CHECK (length(currency) = 3 AND currency = upper(currency)),
			amount   INTEGER NOT NULL
		) STRICT`,
		`INSERT INTO wallet_v2 (currency, amount)
			SELECT upper(currency), SUM(amount) FROM wallet GROUP BY upper(currency)`,
		`DROP TABLE wallet`,
		`ALTER TABLE wallet_v2 RENAME TO wallet`,
	},
}

const (
	defaultLogs   = 50
	maxLogsPerReq = 500
)

type Balance struct {
	Currency string `json:"currency"`
	// Amount is in major units, e.g. "12.30" for GBP or "1230" for JPY.
	Amount string `json:"amount"`
	minor  int64
}

// Zero reports whether the balance is zero, i.e. it was removed.
func (b Balance) Zero() bool { return b.minor == 0 }

func balance(cur string, minor int64) Balance {
	return Balance{Currency: cur, Amount: money.Format(cur, minor), minor: minor}
}

type LogEntry struct {
	ID       int64  `json:"id"`
	Time     string `json:"time"`
	Currency string `json:"currency,omitempty"`
	Action   string `json:"action"`
	// Delta is the signed change in major units; empty if not applicable.
	Delta string `json:"delta,omitempty"`
	Note  string `json:"note,omitempty"`
}

type Wallet struct {
	db  *sql.DB
	now func() time.Time
}

func New(db *sql.DB) *Wallet {
	return &Wallet{db: db, now: time.Now}
}

// ---- reads ----

func (w *Wallet) List(ctx context.Context) ([]Balance, error) {
	rows, err := w.db.QueryContext(ctx, `SELECT currency, amount FROM wallet ORDER BY currency`)
	if err != nil {
		return nil, fmt.Errorf("wallet: query: %w", err)
	}
	defer rows.Close()

	out := []Balance{}
	for rows.Next() {
		var cur string
		var minor int64
		if err := rows.Scan(&cur, &minor); err != nil {
			return nil, fmt.Errorf("wallet: scan: %w", err)
		}
		out = append(out, balance(cur, minor))
	}
	return out, rows.Err()
}

func (w *Wallet) Get(ctx context.Context, currency string) (Balance, error) {
	cur, err := money.NormalizeCurrency(currency)
	if err != nil {
		return Balance{}, err
	}
	minor, err := getMinor(ctx, w.db, cur)
	if errors.Is(err, sql.ErrNoRows) {
		return Balance{}, apperr.NotFoundf("no %s balance", cur)
	}
	if err != nil {
		return Balance{}, err
	}
	return balance(cur, minor), nil
}

func (w *Wallet) Logs(ctx context.Context, limit int) ([]LogEntry, error) {
	switch {
	case limit == 0:
		limit = defaultLogs
	case limit < 0:
		return nil, apperr.Invalidf("limit must not be negative")
	case limit > maxLogsPerReq:
		limit = maxLogsPerReq
	}
	rows, err := w.db.QueryContext(ctx, `
		SELECT id, time, currency, action, delta, note
		FROM wallet_log ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("wallet: query logs: %w", err)
	}
	defer rows.Close()

	logs := []LogEntry{}
	for rows.Next() {
		var e LogEntry
		var cur, note sql.NullString
		var delta sql.NullInt64
		if err := rows.Scan(&e.ID, &e.Time, &cur, &e.Action, &delta, &note); err != nil {
			return nil, fmt.Errorf("wallet: scan log: %w", err)
		}
		e.Currency, e.Note = cur.String, note.String
		if delta.Valid && delta.Int64 != 0 {
			e.Delta = money.Format(strings.ToUpper(e.Currency), delta.Int64)
		}
		logs = append(logs, e)
	}
	return logs, rows.Err()
}

// ---- writes ----

// Set creates a balance, or overwrites one when force is true. The
// amount must be nonzero; deduct a balance to zero to remove it.
func (w *Wallet) Set(ctx context.Context, currency, amount, note string, force bool) (Balance, error) {
	cur, err := money.NormalizeCurrency(currency)
	if err != nil {
		return Balance{}, err
	}
	minor, err := money.Parse(cur, amount)
	if err != nil {
		return Balance{}, err
	}
	if minor == 0 {
		return Balance{}, apperr.Invalidf("amount must be nonzero; deduct the balance to zero to remove it")
	}
	if note, err = checkNote(note); err != nil {
		return Balance{}, err
	}

	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return Balance{}, err
	}
	defer tx.Rollback()

	old, err := getMinor(ctx, tx, cur)
	exists := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Balance{}, err
	}
	if exists && !force {
		return Balance{}, apperr.Conflictf("%s balance already exists (%s); set force to overwrite it, or use add/deduct",
			cur, money.Format(cur, old))
	}
	delta, ok := sub(minor, old)
	if !ok {
		return Balance{}, apperr.Invalidf("change is out of range")
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO wallet (currency, amount) VALUES (?, ?)
		ON CONFLICT(currency) DO UPDATE SET amount = excluded.amount`,
		cur, minor,
	); err != nil {
		return Balance{}, fmt.Errorf("wallet: set: %w", err)
	}
	if err := w.log(ctx, tx, cur, "SET", delta, note); err != nil {
		return Balance{}, err
	}
	return balance(cur, minor), tx.Commit()
}

// Add increases an existing balance by a positive delta.
func (w *Wallet) Add(ctx context.Context, currency, delta, note string) (Balance, error) {
	return w.change(ctx, currency, delta, note, +1, "ADD")
}

// Deduct decreases an existing balance by a positive delta. The result
// may be negative.
func (w *Wallet) Deduct(ctx context.Context, currency, delta, note string) (Balance, error) {
	return w.change(ctx, currency, delta, note, -1, "DEDUCT")
}

func (w *Wallet) change(ctx context.Context, currency, deltaStr, note string, sign int64, action string) (Balance, error) {
	cur, err := money.NormalizeCurrency(currency)
	if err != nil {
		return Balance{}, err
	}
	d, err := money.Parse(cur, deltaStr)
	if err != nil {
		return Balance{}, err
	}
	if d <= 0 {
		return Balance{}, apperr.Invalidf("delta must be positive, got %q", deltaStr)
	}
	if note, err = checkNote(note); err != nil {
		return Balance{}, err
	}

	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return Balance{}, err
	}
	defer tx.Rollback()

	old, err := getMinor(ctx, tx, cur)
	if errors.Is(err, sql.ErrNoRows) {
		return Balance{}, apperr.NotFoundf("no %s balance; use set to create it first", cur)
	}
	if err != nil {
		return Balance{}, err
	}
	signed := sign * d
	next, ok := add(old, signed)
	if !ok {
		return Balance{}, apperr.Invalidf("resulting %s balance is out of range", cur)
	}

	if next == 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM wallet WHERE currency = ?`, cur); err != nil {
			return Balance{}, fmt.Errorf("wallet: delete: %w", err)
		}
		action += " (balance reached 0, removed)"
	} else {
		if _, err := tx.ExecContext(ctx, `UPDATE wallet SET amount = ? WHERE currency = ?`, next, cur); err != nil {
			return Balance{}, fmt.Errorf("wallet: update: %w", err)
		}
	}
	if err := w.log(ctx, tx, cur, action, signed, note); err != nil {
		return Balance{}, err
	}
	return balance(cur, next), tx.Commit()
}

// Normalize removes zero balances left by older versions. It returns the
// removed currency codes.
func (w *Wallet) Normalize(ctx context.Context) ([]string, error) {
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `SELECT currency FROM wallet WHERE amount = 0 ORDER BY currency`)
	if err != nil {
		return nil, fmt.Errorf("wallet: find zero balances: %w", err)
	}
	var zero []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			rows.Close()
			return nil, err
		}
		zero = append(zero, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(zero) == 0 {
		return nil, nil
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM wallet WHERE amount = 0`); err != nil {
		return nil, fmt.Errorf("wallet: delete zero balances: %w", err)
	}
	action := fmt.Sprintf("NORMALIZE: removed zero balances %s", strings.Join(zero, ", "))
	if err := w.log(ctx, tx, "", action, 0, "startup normalisation"); err != nil {
		return nil, err
	}
	return zero, tx.Commit()
}

// Reset deletes every balance. The log is kept and records the reset.
// Transports only expose this in debug mode.
func (w *Wallet) Reset(ctx context.Context, note string) error {
	note, err := checkNote(note)
	if err != nil {
		return err
	}
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `DELETE FROM wallet`)
	if err != nil {
		return fmt.Errorf("wallet: reset: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if err := w.log(ctx, tx, "", fmt.Sprintf("RESET: removed %d balances", n), 0, note); err != nil {
		return err
	}
	return tx.Commit()
}

// ---- helpers ----

type queryRower interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// getMinor returns sql.ErrNoRows if the currency has no balance.
func getMinor(ctx context.Context, q queryRower, cur string) (int64, error) {
	var minor int64
	err := q.QueryRowContext(ctx, `SELECT amount FROM wallet WHERE currency = ?`, cur).Scan(&minor)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("wallet: get %s: %w", cur, err)
	}
	return minor, err
}

func (w *Wallet) log(ctx context.Context, tx *sql.Tx, cur, action string, delta int64, note string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO wallet_log (time, currency, action, delta, note) VALUES (?, ?, ?, ?, ?)`,
		w.now().UTC().Format(time.RFC3339Nano),
		sql.NullString{String: cur, Valid: cur != ""},
		action,
		delta,
		note,
	)
	if err != nil {
		return fmt.Errorf("wallet: write log: %w", err)
	}
	return nil
}

func checkNote(note string) (string, error) {
	note = strings.TrimSpace(note)
	if note == "" {
		return "", apperr.Invalidf("note is required: say why you are making this change")
	}
	return note, nil
}

func add(a, b int64) (int64, bool) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, false
	}
	return a + b, true
}

func sub(a, b int64) (int64, bool) {
	if b == math.MinInt64 {
		return 0, false
	}
	return add(a, -b)
}
