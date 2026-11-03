package wallet

import (
	"log"
    _ "modernc.org/sqlite"
)

func (w Wallet) Show(currency string) (int64, error) {
	var amount int64

	err := w.db.QueryRow(`
		SELECT amount FROM wallet WHERE currency = ?
	`, currency).Scan(&amount)
    if err != nil {
        log.Printf("", err)
		return 0, err
    }

    return amount, err
}

func (w Wallet) ShowAll() (map[string]int64, error) {
	rows, err := w.db.Query(`
		SELECT currency, amount FROM wallet
	`)
    if err != nil {
        log.Printf("", err)
		return nil, err
    }
	defer rows.Close()

	var wallet = make(map[string]int64)

	for rows.Next() {
		var currency string
		var amount int64

		if err := rows.Scan(&currency, &amount); err != nil {
			return nil, err
		}

		wallet[currency] = amount
	}

    return wallet, err
}