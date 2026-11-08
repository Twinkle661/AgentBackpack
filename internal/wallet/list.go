package wallet

import (
	"fmt"
	"strconv"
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
		var amountInt int

		if err := rows.Scan(
			&entry.Currency,
			&amountInt,
		); err != nil {
			return nil, err
		}

		_, amountStr, err := w.AmountParser(entry.Currency, strconv.Itoa(amountInt) )
		if err != nil {
			return nil, err
		}

		entry.Amount = amountStr
		wallet = append(wallet, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

    return wallet, nil
}

func (w Wallet) ListCurrency(currency string) (WalletEntry, error) {
	var info WalletEntry

	var amountInt int

	err := w.db.QueryRow(`
		SELECT amount FROM wallet WHERE currency = ?
	`, currency).Scan(&amountInt)
    if err != nil {
		return info, err
    }

	_, amountStr, err := w.AmountParser(currency, strconv.Itoa(amountInt) )
	if err != nil {
		return info, err
	}

	info = WalletEntry{
		Currency: currency,
		Amount: amountStr,
	}

    return info, nil
}
