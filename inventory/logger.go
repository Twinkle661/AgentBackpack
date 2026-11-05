package inventory

import (
	"log"
	"time"
    "database/sql"
    _ "modernc.org/sqlite"
)

type inventoryLog struct {
	time time.Time
	item string
	action string
	note string
}

func (i Inventory) logger(tx *sql.Tx, input inventoryLog) (error) {
	_, err := tx.Exec(`
		INSERT INTO inventory_log (time, item, action, note)
		VALUES (?, ?, ?, ?)
		`,
		input.time.UTC().Format(time.RFC3339Nano),
		input.item,
		input.action,
		input.note,
	)
	return err
}


func (i Inventory) loggerInit(force bool) (error) {
	if force {
		_, err := i.db.Exec(`
			DROP TABLE IF EXISTS inventory_log
		`)
		if err != nil {
			log.Printf("", err)
			return err
		}
	}

	_, err := i.db.Exec(`
		CREATE TABLE IF NOT EXISTS inventory_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			time TEXT NOT NULL,
			item TEXT,
			action TEXT NOT NULL,
			note TEXT NOT NULL;
		)
	`)
	if err != nil {
		log.Printf("", err)
		return err
	}

	return nil
}

func (i Inventory) LoggerShow(recent int) ([]inventoryLog, error) {
	rows, err := i.db.Query(`
		SELECT time, item, action, note
		FROM inventory_log
		ORDER BY time DESC
    	LIMIT ?
	`, recent)
    if err != nil {
        log.Printf("", err)
		return nil, err
    }
	defer rows.Close()

	var inventoryLogs []inventoryLog

	for rows.Next() {
		entry := inventoryLog{}
        var timeStr string

        err := rows.Scan(
            &timeStr,
            &entry.item,
            &entry.action,
            &entry.note,
        )
        if err != nil {
            return nil, err
        }

        entry.time, err = time.Parse(time.RFC3339Nano, timeStr)
        if err != nil {
            return nil, err
        }

		inventoryLogs = append(inventoryLogs, entry)
	}

    return inventoryLogs, err
}