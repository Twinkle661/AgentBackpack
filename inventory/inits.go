package inventory

import (
	"log"
	"time"
    "database/sql"
    _ "modernc.org/sqlite"
	"github.com/Twinkle661/AgentBackpack/internal/config"
)


type Inventory struct {
	dataPath string
	db *sql.DB
	config config.Config
}

type InventoryEntry struct {
	item string
	in_hotbar int
	quantity int
	description string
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
			log.Printf("", err)
			return err
		}
	}

	// Init
	_, err = tx.Exec(`
        CREATE TABLE IF NOT EXISTS inventory (
            item TEXT PRIMARY KEY NOT NULL,
			in_hotbar INTEGER UNIQUE,
			quantity INTEGER NOT NULL,
    		description TEXT NOT NULL
        )
    `)
    if err != nil {
        log.Printf("", err)
		return err
    }

	// Logging
	if force {
		err = i.logger(tx, inventoryLog{
			time.Now(),
			"",
			"INIT: FORCE",
			note,
		})
		if err != nil {
			log.Printf("", err)
			return err
		}
	}	// Not logging non descructive init

    return tx.Commit()
}
