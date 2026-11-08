package inventory

import (
	"fmt"
	"time"
	"errors"
	"slices"
	"database/sql"
)

func (i Inventory) Put(entry InventoryEntry, note string,) error {
	// Verify Input
	if entry.Item == "" {
		err := fmt.Errorf("[WARN] Inventory DB - Put - Must specify item")
		return err
	}

	if entry.Description == "" {
		err := fmt.Errorf("[WARN] Inventory DB - Put - Must have Description")
		return err
	}

	if note == "" {
		err := fmt.Errorf("[WARN] Inventory DB - Put - Must have note")
		return err
	}

	if !(entry.Quantity > 0) {
		err := fmt.Errorf("[WARN] Inventory DB - Put - Quantity Must be at least 1")
		return err
	}

	// Check Exists
	itemFound, err := i.listItem(entry.Item)
	if err == nil {
		err = fmt.Errorf("[WARN] Inventory DB - Put - Item existed, use Patch instead: %v", itemFound)
		return err
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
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
		entry.Item,
		entry.InHotbar,
		entry.Quantity,
		entry.Description,
	)
    if err != nil {
		err = fmt.Errorf("[ERROR] Inventory DB - Put - attempt to insert item: %w", err)
        return err
    }

	// Log
	logEntry := InventoryLog{
		time.Now(),
		entry.Item,
		fmt.Sprintf(
			"PUT: InHotbar = %t, Quantity = %d, Description = %s",
			entry.InHotbar,
			entry.Quantity,
			entry.Description,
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
	// Verify input
	if !slices.Contains(inventoryFields, field) || field == "ID" {
		err := fmt.Errorf("[WARN] Inventory DB - Patch - Invalid field: %s", field)
		return err
	}

	if item == "" {
		err := fmt.Errorf("[WARN] Inventory DB - Patch - Must specify item")
		return err
	} 

	_, err:= i.listItem(item)
	if errors.Is(err, sql.ErrNoRows) {
		err = fmt.Errorf("[WARN] Inventory DB - Patch - Item not exist")
		return err
	}else if err != nil {
        return err
    }

	if note == "" {
		err := fmt.Errorf("[WARN] Inventory DB - Patch - Must have note")
		return err
	}

	// Value type exame
	// _, ok := value.(bool)
	// if field == "in_hotbar" && !ok {
	// 	err := fmt.Errorf("[WARN] Inventory DB - Patch - Wrong value type")
	// 	return err
	// }

	// _, ok = value.(int)
	// if field == "quantity" && !ok {
	// 	err := fmt.Errorf("[WARN] Inventory DB - Patch - Wrong value type")
	// 	return err
	// }

	// _, ok = value.(string)
	// if field == "description" && !ok {
	// 	err := fmt.Errorf("[WARN] Inventory DB - Patch - Wrong value type")
	// 	return err
	// }

	// Begin
	tx, err := i.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	// Collect old value
	var oldValue any
	query := fmt.Sprintf(`SELECT %s
		FROM inventory 
		WHERE item = (?)`, field)
	
	err = tx.QueryRow(query, item).Scan(&oldValue)
	if err != nil {
		return err
	}

	// Patch
	query = fmt.Sprintf(`UPDATE inventory
		SET %s = (?) 
		WHERE item = (?)`, field)

	_, err = tx.Exec(
		query,
		value,
		item,
	)
    if err != nil {
		err := fmt.Errorf("[ERROR] Inventory DB - Patch - attempt to Patch: %w", err)
        return err
    }

	// Log
	logEntry := InventoryLog{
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
	// Verify input
	if item == "" {
		err := fmt.Errorf("[WARN] Inventory DB - Patch - Must specify item")
		return err
	} 

	if note == "" {
		err := fmt.Errorf("[WARN] Inventory DB - Put - Must have note")
		return err
	}

	// Check Exists
	_, err := i.listItem(item)
	if errors.Is(err, sql.ErrNoRows) {
		err = fmt.Errorf("[ERROR] Inventory DB - Drop - Item not exist")
		return err
	}else if err != nil {
        return err
    }

	// Begin
	tx, err := i.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	// Drop
	dropResult, err := tx.Exec(`DELETE FROM inventory WHERE item = (?);`,
		item,
	)
    if err != nil {
		err := fmt.Errorf("[ERROR] Inventory DB - Drop - attempt to Delete item: %w", err)
        return err
    }


    // Exam success
    rowsAffected, err := dropResult.RowsAffected()
    if err != nil {
        return err
    } else if rowsAffected != 1 {
		err := fmt.Errorf("[ERROR] Inventory DB - Drop - Drop not act as expected: item = %s", item)
        return err
	}

	// Log
	logEntry := InventoryLog{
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
