package wallet

import (
	"fmt"
	"time"
	"errors"
    "database/sql"
)

func (w Wallet) Set(entry WalletEntry, note string, force bool) error {
	// Input Verification
	if len(entry.Currency) != 3 {
		err := fmt.Errorf("[WARN] Wallet DB - Set - Currency code should be according to ISO 4217 have 3 letters")
		return err
	}

	amount, _, err := w.AmountParser(entry.Currency, entry.Amount)
	if err != nil {
		return err
	}
	if amount == 0 {
		err := fmt.Errorf("[WARN] Wallet DB - Set - Amount cannot be 0")
		return err
	}

	if note == "" {
		err := fmt.Errorf("[WARN] Wallet DB - Set - Must have note")
		return err
	}

	// Check Exists
	currencyFound, err := w.ListCurrency(entry.Currency)
	if err == nil && !force {
		err = fmt.Errorf("[WARN] Wallet DB - Set - Currency existed, set Force to true to update: exists = %v", currencyFound)
		return err
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
        return err
    }

	tx, err := w.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	// Set
	_, err = tx.Exec(`
		INSERT INTO wallet (currency, amount)
		VALUES (?, ?) 
		ON CONFLICT(currency)
		DO UPDATE SET amount = excluded.amount`,
		entry.Currency,
		amount,
	)
    if err != nil {
		err = fmt.Errorf("[ERROR] Wallet DB - Set - attempt to insert currency: %w", err)
        return err
    }

	// log
	logEntry := WalletLog{
		time.Now(),
		entry.Currency,
		"Set currency amount",
		amount,
		note,
	}
	err = w.logger(tx, logEntry)
	if err != nil {
        return err
    }

    return tx.Commit()
}

func (w Wallet) actionVerify(currency string, delta int64) error {
	// Check Exists
	if currency == "" {
		err := fmt.Errorf("[WARN] Wallet DB - Add/Deduct - Must specify currency.")
		return err
	}

	if delta <= 0 {
		err := fmt.Errorf("[WARN] Wallet DB - Add/Deduct - Delta must be positive.")
		return err
	}

	_, err := w.ListCurrency(currency)
	if errors.Is(err, sql.ErrNoRows) {
		err = fmt.Errorf("[WARN] Wallet DB - Add/Deduct - Currency value does not exist, use set instead")
		return err
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
        return err
    }

	return nil
}

func (w Wallet) Add(currency string, deltaStr string, note string) error {
	delta, _, err := w.AmountParser(currency, deltaStr)
	if err != nil {
		return err
	}

	// Check Exists
	err = w.actionVerify(currency, delta)
	if err != nil {
		return err
	}

	tx, err := w.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	// Add
	_, err = tx.Exec(`
		INSERT INTO wallet (currency, amount)
		VALUES (?, ?) 
		ON CONFLICT(currency)
		DO UPDATE SET amount = wallet.amount + excluded.amount`,
		currency,
		delta,
	)
    if err != nil {
		err = fmt.Errorf("[ERROR] Wallet DB - Add - Attempt to add:%w", err)
        return err
    }

	//log
	logEntry := WalletLog{
		time.Now(),
		currency,
		"Add currency amount",
		delta,
		note,
	}
	err = w.logger(tx, logEntry)
	if err != nil {
        return err
    }

    return tx.Commit()
}

func (w Wallet) Deduct(currency string, deltaStr string, note string) error {
	delta, _, err := w.AmountParser(currency, deltaStr)
	if err != nil {
		return err
	}

	// Check Exists
	err = w.actionVerify(currency, delta)
	if err != nil {
		return err
	}

	tx, err := w.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

	// Deduct
	_, err = tx.Exec(`
		INSERT INTO wallet (currency, amount)
		VALUES (?, ?) 
		ON CONFLICT(currency)
		DO UPDATE SET amount = wallet.amount + excluded.amount`,
		currency,
		-delta,
	)
    if err != nil {
		err = fmt.Errorf("[ERROR] Wallet DB - Deduct - Attempt to deduct:%w", err)
        return err
    }

	//log
	logEntry := WalletLog{
		time.Now(),
		currency,
		"Deduct currency amount",
		delta,
		note,
	}
	err = w.logger(tx, logEntry)
	if err != nil {
        return err
    }

    return tx.Commit()
}