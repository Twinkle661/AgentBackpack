package wallet

import (
	"fmt"
	"time"
	"strings"
    "database/sql"
    _ "modernc.org/sqlite"
)

func New(db *sql.DB) (Wallet, string, error) {
    w := Wallet{
        db: db,
    }

	err := w.loggerInit(false)
    if err != nil {
		return w, "", err
    }

	err = w.Init("New", false)
	if err != nil {
		return w, "", err
	}

	info, err := w.Normalize()
	if err != nil {
		return w, "", err
	}

	return w, info, nil
}

type Wallet struct {
	db *sql.DB
}

type WalletEntry struct {
	Currency	string	`db:"currency"`
	Amount		string	`db:"amount"`
}

func (w Wallet) Init(note string, force bool) error {
	tx, err := w.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	// Force Init
	if force {
		_, err = tx.Exec(`
			DROP TABLE IF EXISTS wallet
		`)
		if err != nil {
			err = fmt.Errorf("[ERROR] Wallet DB - Init - attempt to drop table: %w", err)
			return err
		}
	}

	// Init
	_, err = tx.Exec(`
        CREATE TABLE IF NOT EXISTS wallet (
            currency TEXT PRIMARY KEY NOT NULL,
            amount INTEGER NOT NULL
        )
    `)
    if err != nil {
		err = fmt.Errorf("[ERROR] Wallet DB - Init - attempt to create table: %w", err)
		return err
    }

	// Logging
	if force {
		err = w.logger(tx, WalletLog{
			time.Now(),
			"",
			"INIT: FORCE",
			0,
			note,
		})
		if err != nil {
			return err
		}
	}	// Not logging non descructive init

    return tx.Commit()
}

func (w Wallet) Normalize() (string, error) {
	var infoList []string

	tx, err := w.db.Begin()
    if err != nil {
        return "", err
    }
    defer tx.Rollback()		

	// Remove 0 values
	zeroRows, err := tx.Query(`
		SELECT currency
		FROM wallet
		WHERE amount = 0
	`)
	if err != nil {
		return  "", err
	}

	var zeroCurrencies []string

	for zeroRows.Next() {
		var zeroCurrency string

		if err := zeroRows.Scan(&zeroCurrency); err != nil {
			return "", err
		}

		zeroCurrencies = append(zeroCurrencies, zeroCurrency)
	}

	if len(zeroCurrencies) != 0 {
		// Delete
		deleteResult, err := tx.Exec(`
			DELETE FROM wallet
			WHERE amount = 0
		`)
		if err != nil {
			return "", err
		}

		// Verify deleted
		affected, err := deleteResult.RowsAffected()
		if err != nil {
			return "", err
		} else if int(affected) != len(zeroCurrencies) {
			err := fmt.Errorf("[ERROR] Wallet DB - Normalize - Delete zero value currencies not act as expected")
			return "", err
		}

		actInfo := fmt.Sprintf("Removed 0 Amount Currencies: %v", zeroCurrencies)

		// Log
		logEntry := WalletLog{
			time.Now(),
			"",
			actInfo,
			0,
			"Normalizing",
		}
		err = w.logger(tx, logEntry)
		if err != nil {
			return "", err
		}

		// Append info
		infoList = append(infoList, actInfo)
	}

	// Return
	err = tx.Commit()
	if err != nil {
		return "", err
	}
	
	info := strings.Join(infoList, "\n")
	return info, nil
}