package wallet

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/Twinkle661/AgentBackpack/internal/apperr"
	"github.com/Twinkle661/AgentBackpack/internal/store"
)

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func newTest(t *testing.T) *Wallet {
	t.Helper()
	db := openDB(t)
	if err := store.Migrate(context.Background(), db, store.Module{Name: "wallet", Steps: Schema}); err != nil {
		t.Fatal(err)
	}
	return New(db)
}

func wantKind(t *testing.T, err error, k apperr.Kind) {
	t.Helper()
	if got := apperr.KindOf(err); err == nil || got != k {
		t.Fatalf("error = %v (kind %v), want kind %v", err, got, k)
	}
}

func TestSetAddDeduct(t *testing.T) {
	ctx := context.Background()
	w := newTest(t)

	b, err := w.Set(ctx, "gbp", "10", "start", false)
	if err != nil || b.Currency != "GBP" || b.Amount != "10.00" {
		t.Fatalf("Set = %+v, %v", b, err)
	}
	_, err = w.Set(ctx, "GBP", "5", "again", false)
	wantKind(t, err, apperr.Conflict)
	_, err = w.Set(ctx, "GBP", "0", "zero", true)
	wantKind(t, err, apperr.Invalid)

	if b, err = w.Add(ctx, "GBP", "2.5", "found"); err != nil || b.Amount != "12.50" {
		t.Fatalf("Add = %+v, %v", b, err)
	}
	_, err = w.Add(ctx, "GBP", "-1", "neg")
	wantKind(t, err, apperr.Invalid)
	_, err = w.Add(ctx, "EUR", "1", "missing")
	wantKind(t, err, apperr.NotFound)
	_, err = w.Add(ctx, "GBP", "1", "")
	wantKind(t, err, apperr.Invalid)

	// Negative balances are allowed.
	if b, err = w.Deduct(ctx, "GBP", "20", "spent"); err != nil || b.Amount != "-7.50" {
		t.Fatalf("Deduct = %+v, %v", b, err)
	}
	if b, err = w.Set(ctx, "GBP", "3.00", "fix", true); err != nil || b.Amount != "3.00" {
		t.Fatalf("Set force = %+v, %v", b, err)
	}
}

func TestZeroBalanceRemoved(t *testing.T) {
	ctx := context.Background()
	w := newTest(t)
	if _, err := w.Set(ctx, "JPY", "500", "n", false); err != nil {
		t.Fatal(err)
	}
	b, err := w.Deduct(ctx, "jpy", "500", "spent all")
	if err != nil || !b.Zero() || b.Amount != "0" {
		t.Fatalf("Deduct to zero = %+v, %v", b, err)
	}
	_, err = w.Get(ctx, "JPY")
	wantKind(t, err, apperr.NotFound)

	list, err := w.List(ctx)
	if err != nil || list == nil || len(list) != 0 {
		t.Fatalf("List = %v, %v; want non-nil empty slice", list, err)
	}
}

func TestLogs(t *testing.T) {
	ctx := context.Background()
	w := newTest(t)
	if _, err := w.Set(ctx, "GBP", "10", "a", false); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Deduct(ctx, "GBP", "1.25", "b"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Set(ctx, "GBP", "4", "c", true); err != nil {
		t.Fatal(err)
	}
	logs, err := w.Logs(ctx, 10)
	if err != nil || len(logs) != 3 {
		t.Fatalf("Logs = %+v, %v", logs, err)
	}
	// newest first; deltas are signed changes
	want := []struct{ action, delta string }{{"SET", "-4.75"}, {"DEDUCT", "-1.25"}, {"SET", "10.00"}}
	for i, exp := range want {
		if logs[i].Action != exp.action || logs[i].Delta != exp.delta {
			t.Errorf("log %d = %+v, want %s %s", i, logs[i], exp.action, exp.delta)
		}
	}
}

func TestLegacyMigration(t *testing.T) {
	ctx := context.Background()
	db := openDB(t)
	// Schema and data as written by versions before migrations existed.
	for _, q := range []string{
		`CREATE TABLE wallet (currency TEXT PRIMARY KEY NOT NULL, amount INTEGER NOT NULL)`,
		`INSERT INTO wallet VALUES ('GBP', 1000), ('gbp', 250), ('JPY', 0)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.Migrate(ctx, db, store.Module{Name: "wallet", Steps: Schema}); err != nil {
		t.Fatal(err)
	}
	// Running again is a no-op.
	if err := store.Migrate(ctx, db, store.Module{Name: "wallet", Steps: Schema}); err != nil {
		t.Fatal(err)
	}

	w := New(db)
	removed, err := w.Normalize(ctx)
	if err != nil || len(removed) != 1 || removed[0] != "JPY" {
		t.Fatalf("Normalize = %v, %v", removed, err)
	}
	b, err := w.Get(ctx, "GBP")
	if err != nil || b.Amount != "12.50" {
		t.Fatalf("merged GBP = %+v, %v", b, err)
	}
	if _, err := db.Exec(`INSERT INTO wallet VALUES ('eur', 1)`); err == nil {
		t.Fatal("lower-case currency should violate the new CHECK")
	}
}
