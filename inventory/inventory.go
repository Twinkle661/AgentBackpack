package inventory

import (
	"fmt"
	"time"
	"strings"
    "database/sql"
    _ "modernc.org/sqlite"
	"github.com/Twinkle661/AgentBackpack/internal/config"
)

func New(db *sql.DB, cfg config.Config) (Inventory, string, error) {
    inv := Inventory{
        db:     db,
        config: cfg,
    }

	err := inv.Init("New", false)
	if err != nil {
		return inv, "", err
	}

	info, err := inv.Verify()
	if err != nil {
		return inv, "", err
	}

	return inv, info, nil
}

type Inventory struct {
	db *sql.DB
	config config.Config
}

type InventoryEntry struct {
	Item string
	InHotbar bool
	Quantity int
	Description string
}

var inventoryFields = []string {
	"item",
	"in_hotbar",
	"quantity",
	"description",
}

func (i Inventory) Init(note string, force bool) error {
	err := i.loggerInit(false)
    if err != nil {
        return err
    }
	
	tx, err := i.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	// Force Init
	if force {
		_, err = tx.Exec(`
			DROP TABLE IF EXISTS inventory
		`)
		if err != nil {
			err = fmt.Errorf("[ERROR] Inventory DB - Init - attempt to drop table: %v", err)
			return err
		}
	}

	// Init
	_, err = tx.Exec(`
        CREATE TABLE IF NOT EXISTS inventory (
            item TEXT PRIMARY KEY NOT NULL,
			in_hotbar BOOL,
			quantity INTEGER NOT NULL,
    		description TEXT NOT NULL
        )
    `)
    if err != nil {
        err = fmt.Errorf("[ERROR] Inventory DB - Init - attempt to create table: %v", err)
		return err
    }

	// Logging
	if force {
		err = i.logger(tx, InventoryLog{
			time.Now(),
			"",
			"INIT: FORCE",
			note,
		})
		if err != nil {
			return err
		}
	}	// Not logging non descructive init

    return tx.Commit()
}

func (i Inventory) Verify() (string, error) {
	var infoList []string

	// Verify Hotbar slots
	rows, err := i.db.Query(`
		SELECT item
		FROM inventory
		WHERE in_hotbar IS TRUE
	`)
    if err != nil {
        err = fmt.Errorf("[ERROR] Inventory DB - Verify - attempt to verify hotbar: %v", err)
		return "", err
    }
	defer rows.Close()

	var hotbarCount int
	for rows.Next() {
		hotbarCount++
	}
	if err := rows.Err(); err != nil {
		return "", err
	}

	hotbarLimit := i.config.Inventory.Hotbar_slots
	if hotbarCount > hotbarLimit {
		infoList = append(infoList, fmt.Sprintf("[WARN] Inventory Hotbar Items exceeded limit: limit %d, exist %d. Use Inventory.List to check.", hotbarLimit, hotbarCount))
	}

	// Return
	info := strings.Join(infoList, "\n")
	return info, nil
}