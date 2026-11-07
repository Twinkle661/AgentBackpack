package inventory

import (
	"fmt"
)


func (i Inventory) List() ([]InventoryEntry, error) {
	rows, err := i.db.Query(`
		SELECT item, in_hotbar, quantity, description, 
		FROM inventory;
	`)
    if err != nil {
		err = fmt.Errorf("[WARN] Inventory DB - List - attempt to select items: %v", err)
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

func (i Inventory) ListHotbar() ([]InventoryEntry, error) {
	rows, err := i.db.Query(`
		SELECT item, in_hotbar, quantity, description
		FROM inventory
		WHERE in_hotbar IS TRUE
		ORDER BY item DESC
		LIMIT (?)
	`, i.config.Inventory.Hotbar_slots)
    if err != nil {
		err = fmt.Errorf("[WARN] Inventory DB - ListHotbar - attempt to select items: %v", err)
		return nil, err
    }
	defer rows.Close()

	var hotitems []InventoryEntry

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

		hotitems = append(hotitems, entry)
	}

    return hotitems, nil
}

func (i Inventory) listItem(item string) (InventoryEntry, error) {
	var result InventoryEntry

	err := i.db.QueryRow(`
		SELECT item, in_hotbar, quantity, description
		FROM inventory
		WHERE item = (?);
	`, item).Scan(
		&result.item,
        &result.in_hotbar,
        &result.quantity,
        &result.description,
	)
    if err != nil {
		err = fmt.Errorf("[WARN] Inventory DB - listItem - attempt to select item: %v", err)
		return result, err
    }

    return result, nil
}
