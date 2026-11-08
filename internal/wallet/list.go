package wallet

import (
	"fmt"
)


func (w Wallet) List() ([]WalletEntry, error) {
	rows, err := w.db.Query(`
		SELECT currency, amount FROM wallet
	`)
    if err != nil {
		err = fmt.Errorf("[WARN] Wallet DB - List - attempt to select currencies: %w", err)
		return nil, err
    }
	defer rows.Close()

	var wallet []WalletEntry

	for rows.Next() {
		entry := WalletEntry{}

		if err := rows.Scan(
			&entry.Currency,
			&entry.Amount,
		); err != nil {
			return nil, err
		}

		wallet = append(wallet, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

    return wallet, nil
}

func (w Wallet) ListCurrency(currency string) (WalletEntry, error) {
	var info WalletEntry

	var amount int64

	err := w.db.QueryRow(`
		SELECT amount FROM wallet WHERE currency = ?
	`, currency).Scan(&amount)
    if err != nil {
		return info, err
    }

	info = WalletEntry{
		Currency: currency,
		Amount: amount,
	}

    return info, nil
}
