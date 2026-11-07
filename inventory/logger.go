package inventory

import (
	"fmt"
	"time"
    "database/sql"
    _ "modernc.org/sqlite"
)

type InventoryLog struct {
	Time time.Time
	Item string
	Action string
	Note string
}

func (i Inventory) logger(tx *sql.Tx, input InventoryLog) (error) {
	_, err := tx.Exec(`
		INSERT INTO inventory_log (time, item, action, note)
		VALUES (?, ?, ?, ?)
		`,
		input.Time.UTC().Format(time.RFC3339Nano),
		input.Item,
		input.Action,
		input.Note,
	)
	if err != nil {
		err = fmt.Errorf("[ERROR] Inventory DB - logger - attempt to insert log: %w", err)
		return err
	}
	return nil
}

func (i Inventory) loggerInit(force bool) (error) {
	if force {
		_, err := i.db.Exec(`
			DROP TABLE IF EXISTS inventory_log
		`)
		if err != nil {
			err = fmt.Errorf("[ERROR] Inventory DB - loggerInit - attempt to drop table: %w", err)
			return err
		}
	}

	_, err := i.db.Exec(`
		CREATE TABLE IF NOT EXISTS inventory_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			time TEXT NOT NULL,
			item TEXT,
			action TEXT NOT NULL,
			note TEXT NOT NULL
		)
	`)
	if err != nil {
		err = fmt.Errorf("[ERROR] Inventory DB - loggerInit - attempt to create table: %w", err)
		return err
	}

	return nil
}

func (i Inventory) LoggerShow(recent int) ([]InventoryLog, error) {
	rows, err := i.db.Query(`
		SELECT time, item, action, note
		FROM inventory_log
		ORDER BY time DESC
    	LIMIT ?
	`, recent)
    if err != nil {
		err = fmt.Errorf("[ERROR] Inventory DB - LoggerShow - attempt to show recents: %w", err)
		return nil, err
    }
	defer rows.Close()

	var inventoryLogs []InventoryLog

	for rows.Next() {
		entry := InventoryLog{}
        var timeStr string

        err := rows.Scan(
            &timeStr,
            &entry.Item,
            &entry.Action,
            &entry.Note,
        )
        if err != nil {
            return nil, err
        }

        entry.Time, err = time.Parse(time.RFC3339Nano, timeStr)
        if err != nil {
			err = fmt.Errorf("[ERROR] Inventory DB - LoggerShow - attempt to parse time: %w", err)
            return nil, err
        }

		inventoryLogs = append(inventoryLogs, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

    return inventoryLogs, nil
}