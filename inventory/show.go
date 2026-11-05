package inventory

import (
	"log"
    _ "modernc.org/sqlite"
)


func (i Inventory) List() ([]InventoryEntry, error) {
	rows, err := i.db.Query(`
		SELECT item, in_hotbar, quantity, description, 
		FROM inventory;
	`)
    if err != nil {
        log.Printf("", err)
		return nil, err
    }
	defer rows.Close()

	var inventories []InventoryEntry

	for rows.Next() {
		entry := InventoryEntry{}

		if err := rows.Scan(
			&entry.item,
			&entry.in_hotbar,
			&entry.quantity,
			&entry.description,
		); err != nil {
			return nil, err
		}

		inventories = append(inventories, entry)
	}

    return inventories, nil
}

func (i Inventory) ListHotkeys() ([]InventoryEntry, error) {
	rows, err := i.db.Query(`
		SELECT item, in_hotbar, quantity, description
		FROM inventory
		WHERE in_hotbar IS TRUE
	`)
    if err != nil {
        log.Printf("", err)
		return nil, err
    }
	defer rows.Close()

	var hotkeys []InventoryEntry

	for rows.Next() {
		entry := InventoryEntry{}

		if err := rows.Scan(
			&entry.item,
			&entry.in_hotbar,
			&entry.quantity,
			&entry.description,
		); err != nil {
			return nil, err
		}

		hotkeys = append(hotkeys, entry)
	}

    return hotkeys, err
}

func (i Inventory) listItem(item string) (InventoryEntry, error) {
	var result InventoryEntry

	err := i.db.QueryRow(`
		SELECT item, in_hotbar, quantity, description
		FROM inventory
		WHERE item = (?);
	`, item).Scan(&result)
    if err != nil {
        log.Printf("", err)
		return result, err
    }

    return result, err
}
