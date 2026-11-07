package inventory

import (
	"fmt"
	"errors"
	"time"
	"database/sql"
	"reflect"
)

func (i Inventory) Put(entry InventoryEntry, note string,) error {
	itemFound, err := i.listItem(entry.item)
	if err == nil {
		err = fmt.Errorf("[WARN] Inventory DB - Put - Item existed, use Patch instead: %v", itemFound)
		return err
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	tx, err := i.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	// Put
	_, err = tx.Exec(`
		INSERT INTO inventory 
		(item, in_hotbar, quantity, description)
		VALUES (?, ?, ?, ?)
		`,
		entry.item,
		entry.in_hotbar,
		entry.quantity,
		entry.description,
	)
    if err != nil {
		err = fmt.Errorf("[ERROR] Inventory DB - Put - attempt to insert item: %v", err)
        return err
    }

	// Log
	logEntry := inventoryLog{
		time.Now(),
		entry.item,
		fmt.Sprintf(
			"PUT: In_hotbar = %t, Quantity = %d, Description = %s",
			entry.in_hotbar,
			entry.quantity,
			entry.description,
		),
		note,
	}
	err = i.logger(tx, logEntry)
	if err != nil {
        return err
    }

    return tx.Commit()
}

func (i Inventory) Patch(
	item string,
	field string,
	value any,
	note string,
) error {
	// Verify fields
	t := reflect.TypeOf(InventoryEntry{})
	_, exists := t.FieldByName(field)
	if !exists || field == "ID" {
		err := fmt.Errorf("[ERROR] Inventory DB - Patch - Invalid field: %s", field)
		return err
	}

	if item == "" {
		err := fmt.Errorf("[ERROR] Inventory DB - Patch - Must specify item")
		return err
	} 

	// Begin
	tx, err := i.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	oldEntry, err:= i.listItem(item)
	if err != nil {
        return err
    }

	oldValue := reflect.ValueOf(oldEntry).FieldByName(field).Interface()

	// Patch
	query := fmt.Sprintf(`UPDATE inventory (%s)
		VALUES (?) 
		WHERE item = (?)`, field)

	_, err = tx.Exec(
		query,
		value,
		item,
	)
    if err != nil {
		err := fmt.Errorf("[ERROR] Inventory DB - Patch - attempt to Patch: %v", err)
        return err
    }

	// Log
	logEntry := inventoryLog{
		time.Now(),
		item,
		fmt.Sprintf(
			"PATCH: field = %s, %v -> %v",
			field,
			oldValue,
			value,
		),
		note,
	}
	err = i.logger(tx, logEntry)
	if err != nil {
        return err
    }

    return tx.Commit()
}

func (i Inventory) Drop(
	item string,
	note string,
) error {

	// Begin
	tx, err := i.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	// Drop
	_, err = tx.Exec(`DELETE FROM inventory WHERE (?);`,
		item,
	)
    if err != nil {
		err := fmt.Errorf("[ERROR] Inventory DB - Drop - attempt to Delete item: %v", err)
        return err
    }

	// Log
	logEntry := inventoryLog{
		time.Now(),
		item,
		"DROP ITEM",
		note,
	}
	err = i.logger(tx, logEntry)
	if err != nil {
        return err
    }

    return tx.Commit()
}
