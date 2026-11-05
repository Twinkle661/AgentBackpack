package inventory

import (
	"log"
	"fmt"
	"time"
	"reflect"
)

func (i Inventory) Put(entry InventoryEntry, note string,) error {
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
		ON CONFLICT DO NOTHING;
		`,
		entry.item,
		entry.in_hotbar,
		entry.quantity,
		entry.description,
	)
    if err != nil {
		log.Printf("", err)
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
		log.Printf("", err)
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

	// Verify field
	t := reflect.TypeOf(InventoryEntry{})
	_, exists := t.FieldByName(field)
	if !exists || field == "ID" {
		return fmt.Errorf("invalid field: %s", field)
	}

	if item == "" {
		return fmt.Errorf("Item cannot be empty")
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
		log.Printf("", err)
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
		log.Printf("", err)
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
		log.Printf("", err)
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
		log.Printf("", err)
        return err
    }

    return tx.Commit()
}
