package inventory

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Twinkle661/AgentBackpack/internal/apperr"
	"github.com/Twinkle661/AgentBackpack/internal/store"
)

func newTest(t *testing.T, slots int) *Inventory {
	t.Helper()
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := store.Migrate(ctx, db, store.Module{Name: "inventory", Steps: Schema}); err != nil {
		t.Fatal(err)
	}
	inv, err := New(db, slots)
	if err != nil {
		t.Fatal(err)
	}
	return inv
}

func ptr[T any](v T) *T { return &v }

func wantKind(t *testing.T, err error, k apperr.Kind) {
	t.Helper()
	if got := apperr.KindOf(err); err == nil || got != k {
		t.Fatalf("error = %v (kind %v), want kind %v", err, got, k)
	}
}

func TestPutGetList(t *testing.T) {
	ctx := context.Background()
	inv := newTest(t, 3)

	items, err := inv.List(ctx)
	if err != nil || items == nil || len(items) != 0 {
		t.Fatalf("empty List = %v, %v; want non-nil empty slice", items, err)
	}

	if _, err := inv.Put(ctx, Item{Name: "apple", Quantity: 2, Description: "red"}, "found"); err != nil {
		t.Fatal(err)
	}
	_, err = inv.Put(ctx, Item{Name: "apple", Quantity: 1, Description: "x"}, "again")
	wantKind(t, err, apperr.Conflict)

	got, err := inv.Get(ctx, " apple ")
	if err != nil || got.Quantity != 2 {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	_, err = inv.Get(ctx, "pear")
	wantKind(t, err, apperr.NotFound)

	for _, bad := range []struct {
		it   Item
		note string
	}{
		{Item{Name: "", Quantity: 1, Description: "d"}, "n"},
		{Item{Name: "a", Quantity: 0, Description: "d"}, "n"},
		{Item{Name: "a", Quantity: 1, Description: " "}, "n"},
		{Item{Name: "a", Quantity: 1, Description: "d"}, ""},
	} {
		_, err := inv.Put(ctx, bad.it, bad.note)
		wantKind(t, err, apperr.Invalid)
	}
}

func TestHotbarLimit(t *testing.T) {
	ctx := context.Background()
	inv := newTest(t, 2)

	for _, n := range []string{"a", "b"} {
		if _, err := inv.Put(ctx, Item{Name: n, InHotbar: true, Quantity: 1, Description: "d"}, "n"); err != nil {
			t.Fatal(err)
		}
	}
	_, err := inv.Put(ctx, Item{Name: "c", InHotbar: true, Quantity: 1, Description: "d"}, "n")
	wantKind(t, err, apperr.Conflict)
	if _, err := inv.Get(ctx, "c"); apperr.KindOf(err) != apperr.NotFound {
		t.Fatal("failed Put must roll back")
	}

	if _, err := inv.Put(ctx, Item{Name: "c", Quantity: 1, Description: "d"}, "n"); err != nil {
		t.Fatal(err)
	}
	_, err = inv.Update(ctx, "c", Patch{InHotbar: ptr(true)}, "n")
	wantKind(t, err, apperr.Conflict)

	// Editing an item already in the hotbar is fine even when full.
	if _, err := inv.Update(ctx, "a", Patch{Quantity: ptr(int64(5))}, "n"); err != nil {
		t.Fatal(err)
	}

	hb, err := inv.Hotbar(ctx)
	if err != nil || len(hb) != 2 || hb[0].Name != "a" {
		t.Fatalf("Hotbar = %+v, %v", hb, err)
	}
}

func TestUpdateAndZeroRemoval(t *testing.T) {
	ctx := context.Background()
	inv := newTest(t, 3)
	if _, err := inv.Put(ctx, Item{Name: "rope", Quantity: 3, Description: "long"}, "n"); err != nil {
		t.Fatal(err)
	}

	_, err := inv.Update(ctx, "rope", Patch{}, "n")
	wantKind(t, err, apperr.Invalid)
	_, err = inv.Update(ctx, "rope", Patch{Quantity: ptr(int64(-1))}, "n")
	wantKind(t, err, apperr.Invalid)
	_, err = inv.Update(ctx, "ghost", Patch{Quantity: ptr(int64(1))}, "n")
	wantKind(t, err, apperr.NotFound)

	it, err := inv.Update(ctx, "rope", Patch{Quantity: ptr(int64(1)), Description: ptr("short")}, "cut")
	if err != nil || it.Quantity != 1 || it.Description != "short" {
		t.Fatalf("Update = %+v, %v", it, err)
	}

	it, err = inv.Update(ctx, "rope", Patch{Quantity: ptr(int64(0))}, "used up")
	if err != nil || it.Quantity != 0 {
		t.Fatalf("Update to 0 = %+v, %v", it, err)
	}
	if _, err := inv.Get(ctx, "rope"); apperr.KindOf(err) != apperr.NotFound {
		t.Fatal("item at quantity 0 should be removed")
	}
}

func TestDropAndLogs(t *testing.T) {
	ctx := context.Background()
	inv := newTest(t, 3)
	if _, err := inv.Put(ctx, Item{Name: "key", Quantity: 1, Description: "brass"}, "picked up"); err != nil {
		t.Fatal(err)
	}
	wantKind(t, inv.Drop(ctx, "key", ""), apperr.Invalid)
	wantKind(t, inv.Drop(ctx, "nope", "n"), apperr.NotFound)
	if err := inv.Drop(ctx, "key", "used it"); err != nil {
		t.Fatal(err)
	}

	logs, err := inv.Logs(ctx, 0)
	if err != nil || len(logs) != 2 {
		t.Fatalf("Logs = %+v, %v", logs, err)
	}
	if logs[0].Action != "DROP" || logs[0].Note != "used it" || logs[1].ID >= logs[0].ID {
		t.Fatalf("logs not newest-first: %+v", logs)
	}
}

func TestReset(t *testing.T) {
	ctx := context.Background()
	inv := newTest(t, 3)
	if _, err := inv.Put(ctx, Item{Name: "x", Quantity: 1, Description: "d"}, "n"); err != nil {
		t.Fatal(err)
	}
	if err := inv.Reset(ctx, "debug reset"); err != nil {
		t.Fatal(err)
	}
	items, _ := inv.List(ctx)
	if len(items) != 0 {
		t.Fatalf("items after reset: %+v", items)
	}
}
