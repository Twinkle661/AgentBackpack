package wallet

import (
	"errors"
	"log"
	"time"
    "database/sql"
    _ "modernc.org/sqlite"
)

type Wallet struct {
	dataPath string
	db *sql.DB
}

func (w Wallet) Init(note string, force bool) error {
	err := w.loggerInit(false)
    if err != nil {
        return err
    }
	
	tx, err := w.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	if force {
		_, err = tx.Exec(`
			DROP TABLE IF EXISTS wallet
		`)
		if err != nil {
			log.Printf("", err)
			return err
		}
	}

	_, err = tx.Exec(`
        CREATE TABLE IF NOT EXISTS wallet (
            currency TEXT PRIMARY KEY NOT NULL,
            amount INTEGER NOT NULL
        )
    `)
    if err != nil {
        log.Printf("", err)
		return err
    }


	if force {
		err = w.logger(tx, walletLog{
			time.Now(),
			"initForce",
			"",
			0,
			note,
		})
		if err != nil {
			log.Printf("", err)
			return err
		}
	} else {
		err = w.logger(tx, walletLog{
			time.Now(),
			"init",
			"",
			0,
			note,
		})
		if err != nil {
			log.Printf("", err)
			return err
		}
	}

    return tx.Commit()
}

func (w Wallet) Set(currency string, amount int, note string, force bool) error {
	// Old data check
	oldData, err := w.Show(currency)
    if err != nil && !errors.Is(err, sql.ErrNoRows) {
		log.Printf("", err)
        return err
    }
	if oldData != 0 && !force {
		log.Printf("", err)
        return err
    }

	// Transaction begin
	tx, err := w.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	// Execs
	_, err = tx.Exec(`
		INSERT INTO wallet (currency, amount)
		VALUES (?, ?) 
		ON CONFLICT(currency)
		DO UPDATE SET amount = excluded.amount`,
		currency,
		amount,
	)
    if err != nil {
		log.Printf("", err)
        return err
    }

	err = w.logger(tx, walletLog{
		time.Now(),
		"set",
		currency,
		amount,
		note,
	})
	if err != nil {
		log.Printf("", err)
        return err
    }

    return tx.Commit()
}

func (w Wallet) Add(currency string, amount int, note string) error {
	tx, err := w.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	_, err = tx.Exec(`
		INSERT INTO wallet (currency, amount)
		VALUES (?, ?) 
		ON CONFLICT(currency)
		DO UPDATE SET amount = wallet.amount + excluded.amount`,
		currency,
		amount,
	)
    if err != nil {
		log.Printf("", err)
        return err
    }

	err = w.logger(tx, walletLog{
		time.Now(),
		"add",
		currency,
		amount,
		note,
	})
	if err != nil {
		log.Printf("", err)
        return err
    }

    return tx.Commit()
}

func (w Wallet) Deduct(currency string, amount int, note string) error {
	tx, err := w.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	_, err = tx.Exec(`
		INSERT INTO wallet (currency, amount)
		VALUES (?, ?) 
		ON CONFLICT(currency)
		DO UPDATE SET amount = wallet.amount + excluded.amount`,
		currency,
		-amount,
	)
    if err != nil {
		log.Printf("", err)
        return err
    }

	err = w.logger(tx, walletLog{
		time.Now(),
		"deduct",
		currency,
		amount,
		note,
	})
	if err != nil {
		log.Printf("", err)
        return err
    }

    return tx.Commit()
}