// Package inventory stores the agent's items and the hotbar.
//
// Every change runs in one transaction together with its log entry. An
// item whose quantity reaches zero is removed.
package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Twinkle661/AgentBackpack/internal/apperr"
)

// Schema is the inventory migration history (see store.Module).
// Append new steps; never edit existing ones.
var Schema = [][]string{
	// 1: initial schema (IF NOT EXISTS adopts databases from before migrations).
	{
		`CREATE TABLE IF NOT EXISTS inventory (
			item        TEXT PRIMARY KEY NOT NULL,
			in_hotbar   INTEGER NOT NULL DEFAULT 0 CHECK (in_hotbar IN (0, 1)),
			quantity    INTEGER NOT NULL CHECK (quantity >= 0),
			description TEXT NOT NULL
		) STRICT`,
		`CREATE TABLE IF NOT EXISTS inventory_log (
			id     INTEGER PRIMARY KEY AUTOINCREMENT,
			time   TEXT NOT NULL,
			item   TEXT,
			action TEXT NOT NULL,
			note   TEXT NOT NULL
		)`,
	},
}

const (
	maxNameLen    = 128
	defaultLogs   = 50
	maxLogsPerReq = 500
)

type Item struct {
	Name        string `json:"name"`
	InHotbar    bool   `json:"in_hotbar"`
	Quantity    int64  `json:"quantity"`
	Description string `json:"description"`
}

// Patch lists the fields to change; nil fields are left alone.
type Patch struct {
	InHotbar    *bool
	Quantity    *int64
	Description *string
}

type LogEntry struct {
	ID     int64  `json:"id"`
	Time   string `json:"time"`
	Item   string `json:"item,omitempty"`
	Action string `json:"action"`
	Note   string `json:"note"`
}

type Inventory struct {
	db          *sql.DB
	hotbarSlots int
	now         func() time.Time
}

func New(db *sql.DB, hotbarSlots int) (*Inventory, error) {
	if hotbarSlots < 1 {
		return nil, fmt.Errorf("inventory: hotbar slots must be at least 1, got %d", hotbarSlots)
	}
	return &Inventory{db: db, hotbarSlots: hotbarSlots, now: time.Now}, nil
}

func (inv *Inventory) HotbarSlots() int { return inv.hotbarSlots }

// ---- reads ----

func (inv *Inventory) List(ctx context.Context) ([]Item, error) {
	return inv.query(ctx, `SELECT item, in_hotbar, quantity, description FROM inventory ORDER BY item`)
}

func (inv *Inventory) Hotbar(ctx context.Context) ([]Item, error) {
	return inv.query(ctx, `SELECT item, in_hotbar, quantity, description FROM inventory WHERE in_hotbar = 1 ORDER BY item`)
}

func (inv *Inventory) Get(ctx context.Context, name string) (Item, error) {
	name, err := checkName(name)
	if err != nil {
		return Item{}, err
	}
	return getItem(ctx, inv.db, name)
}

func (inv *Inventory) Logs(ctx context.Context, limit int) ([]LogEntry, error) {
	limit, err := logLimit(limit)
	if err != nil {
		return nil, err
	}
	rows, err := inv.db.QueryContext(ctx, `
		SELECT id, time, item, action, note
		FROM inventory_log ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("inventory: query logs: %w", err)
	}
	defer rows.Close()

	logs := []LogEntry{}
	for rows.Next() {
		var e LogEntry
		var item sql.NullString
		if err := rows.Scan(&e.ID, &e.Time, &item, &e.Action, &e.Note); err != nil {
			return nil, fmt.Errorf("inventory: scan log: %w", err)
		}
		e.Item = item.String
		logs = append(logs, e)
	}
	return logs, rows.Err()
}

// Verify reports problems in existing data, e.g. after hotbar_slots was
// lowered. It does not change anything.
func (inv *Inventory) Verify(ctx context.Context) ([]string, error) {
	var warnings []string
	n, err := countHotbar(ctx, inv.db)
	if err != nil {
		return nil, err
	}
	if n > inv.hotbarSlots {
		warnings = append(warnings, fmt.Sprintf(
			"hotbar holds %d items but only %d slots are configured; new hotbar items will be refused until some are removed",
			n, inv.hotbarSlots))
	}
	return warnings, nil
}

// ---- writes ----

// Put adds a new item. It fails with Conflict if the item exists or the
// hotbar would overflow.
func (inv *Inventory) Put(ctx context.Context, it Item, note string) (Item, error) {
	var err error
	if it.Name, err = checkName(it.Name); err != nil {
		return Item{}, err
	}
	if it.Description = strings.TrimSpace(it.Description); it.Description == "" {
		return Item{}, apperr.Invalidf("description is required")
	}
	if it.Quantity < 1 {
		return Item{}, apperr.Invalidf("quantity must be at least 1, got %d", it.Quantity)
	}
	if note, err = checkNote(note); err != nil {
		return Item{}, err
	}

	tx, err := inv.db.BeginTx(ctx, nil)
	if err != nil {
		return Item{}, err
	}
	defer tx.Rollback()

	if _, err := getItem(ctx, tx, it.Name); err == nil {
		return Item{}, apperr.Conflictf("item %q already exists; update it instead", it.Name)
	} else if apperr.KindOf(err) != apperr.NotFound {
		return Item{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO inventory (item, in_hotbar, quantity, description)
		VALUES (?, ?, ?, ?)`,
		it.Name, it.InHotbar, it.Quantity, it.Description,
	); err != nil {
		return Item{}, fmt.Errorf("inventory: insert: %w", err)
	}
	if it.InHotbar {
		if err := inv.checkHotbar(ctx, tx); err != nil {
			return Item{}, err
		}
	}

	action := fmt.Sprintf("PUT: in_hotbar=%t, quantity=%d, description=%q", it.InHotbar, it.Quantity, it.Description)
	if err := inv.log(ctx, tx, it.Name, action, note); err != nil {
		return Item{}, err
	}
	return it, tx.Commit()
}

// Update changes the given fields of an existing item. Setting quantity
// to 0 removes the item; the returned Item then has Quantity 0.
func (inv *Inventory) Update(ctx context.Context, name string, p Patch, note string) (Item, error) {
	var err error
	if name, err = checkName(name); err != nil {
		return Item{}, err
	}
	if p.InHotbar == nil && p.Quantity == nil && p.Description == nil {
		return Item{}, apperr.Invalidf("nothing to update: give at least one of in_hotbar, quantity, description")
	}
	if p.Quantity != nil && *p.Quantity < 0 {
		return Item{}, apperr.Invalidf("quantity must not be negative, got %d", *p.Quantity)
	}
	if p.Description != nil {
		d := strings.TrimSpace(*p.Description)
		if d == "" {
			return Item{}, apperr.Invalidf("description must not be empty")
		}
		p.Description = &d
	}
	if note, err = checkNote(note); err != nil {
		return Item{}, err
	}

	tx, err := inv.db.BeginTx(ctx, nil)
	if err != nil {
		return Item{}, err
	}
	defer tx.Rollback()

	old, err := getItem(ctx, tx, name)
	if err != nil {
		return Item{}, err
	}

	cur := old
	var changes []string
	if p.InHotbar != nil && *p.InHotbar != old.InHotbar {
		cur.InHotbar = *p.InHotbar
		changes = append(changes, fmt.Sprintf("in_hotbar %t -> %t", old.InHotbar, cur.InHotbar))
	}
	if p.Quantity != nil && *p.Quantity != old.Quantity {
		cur.Quantity = *p.Quantity
		changes = append(changes, fmt.Sprintf("quantity %d -> %d", old.Quantity, cur.Quantity))
	}
	if p.Description != nil && *p.Description != old.Description {
		cur.Description = *p.Description
		changes = append(changes, fmt.Sprintf("description %q -> %q", old.Description, cur.Description))
	}
	if len(changes) == 0 {
		return old, nil // no-op: nothing to write or log
	}

	action := "UPDATE: " + strings.Join(changes, ", ")
	if cur.Quantity == 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM inventory WHERE item = ?`, name); err != nil {
			return Item{}, fmt.Errorf("inventory: delete: %w", err)
		}
		action += "; quantity reached 0, item removed"
	} else {
		if _, err := tx.ExecContext(ctx, `
			UPDATE inventory SET in_hotbar = ?, quantity = ?, description = ?
			WHERE item = ?`,
			cur.InHotbar, cur.Quantity, cur.Description, name,
		); err != nil {
			return Item{}, fmt.Errorf("inventory: update: %w", err)
		}
		if cur.InHotbar && !old.InHotbar {
			if err := inv.checkHotbar(ctx, tx); err != nil {
				return Item{}, err
			}
		}
	}

	if err := inv.log(ctx, tx, name, action, note); err != nil {
		return Item{}, err
	}
	return cur, tx.Commit()
}

func (inv *Inventory) Drop(ctx context.Context, name, note string) error {
	var err error
	if name, err = checkName(name); err != nil {
		return err
	}
	if note, err = checkNote(note); err != nil {
		return err
	}

	tx, err := inv.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `DELETE FROM inventory WHERE item = ?`, name)
	if err != nil {
		return fmt.Errorf("inventory: delete: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return apperr.NotFoundf("item %q not found", name)
	}

	if err := inv.log(ctx, tx, name, "DROP", note); err != nil {
		return err
	}
	return tx.Commit()
}

// Reset deletes every item. The log is kept and records the reset.
// Transports only expose this in debug mode.
func (inv *Inventory) Reset(ctx context.Context, note string) error {
	note, err := checkNote(note)
	if err != nil {
		return err
	}
	tx, err := inv.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `DELETE FROM inventory`)
	if err != nil {
		return fmt.Errorf("inventory: reset: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if err := inv.log(ctx, tx, "", fmt.Sprintf("RESET: removed %d items", n), note); err != nil {
		return err
	}
	return tx.Commit()
}

// ---- helpers ----

type queryRower interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func getItem(ctx context.Context, q queryRower, name string) (Item, error) {
	var it Item
	err := q.QueryRowContext(ctx, `
		SELECT item, in_hotbar, quantity, description
		FROM inventory WHERE item = ?`, name,
	).Scan(&it.Name, &it.InHotbar, &it.Quantity, &it.Description)
	if errors.Is(err, sql.ErrNoRows) {
		return Item{}, apperr.NotFoundf("item %q not found", name)
	}
	if err != nil {
		return Item{}, fmt.Errorf("inventory: get %q: %w", name, err)
	}
	return it, nil
}

func countHotbar(ctx context.Context, q queryRower) (int, error) {
	var n int
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM inventory WHERE in_hotbar = 1`).Scan(&n); err != nil {
		return 0, fmt.Errorf("inventory: count hotbar: %w", err)
	}
	return n, nil
}

// checkHotbar runs after a write that put an item into the hotbar.
func (inv *Inventory) checkHotbar(ctx context.Context, tx *sql.Tx) error {
	n, err := countHotbar(ctx, tx)
	if err != nil {
		return err
	}
	if n > inv.hotbarSlots {
		return apperr.Conflictf("hotbar is full (%d slots); take an item out of the hotbar first", inv.hotbarSlots)
	}
	return nil
}

func (inv *Inventory) query(ctx context.Context, q string, args ...any) ([]Item, error) {
	rows, err := inv.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("inventory: query: %w", err)
	}
	defer rows.Close()

	items := []Item{}
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.Name, &it.InHotbar, &it.Quantity, &it.Description); err != nil {
			return nil, fmt.Errorf("inventory: scan: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (inv *Inventory) log(ctx context.Context, tx *sql.Tx, item, action, note string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO inventory_log (time, item, action, note) VALUES (?, ?, ?, ?)`,
		inv.now().UTC().Format(time.RFC3339Nano),
		sql.NullString{String: item, Valid: item != ""},
		action,
		note,
	)
	if err != nil {
		return fmt.Errorf("inventory: write log: %w", err)
	}
	return nil
}

func checkName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", apperr.Invalidf("item name is required")
	}
	if len(name) > maxNameLen {
		return "", apperr.Invalidf("item name must be at most %d bytes", maxNameLen)
	}
	return name, nil
}

func checkNote(note string) (string, error) {
	note = strings.TrimSpace(note)
	if note == "" {
		return "", apperr.Invalidf("note is required: say why you are making this change")
	}
	return note, nil
}

func logLimit(limit int) (int, error) {
	switch {
	case limit == 0:
		return defaultLogs, nil
	case limit < 0:
		return 0, apperr.Invalidf("limit must not be negative")
	case limit > maxLogsPerReq:
		return maxLogsPerReq, nil
	}
	return limit, nil
}
