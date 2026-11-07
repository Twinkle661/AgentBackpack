package wallet

import (
	"fmt"
	"time"
    "database/sql"
    _ "modernc.org/sqlite"
)

type WalletLog struct {
	Time time.Time
	Currency string
	Action string
	Delta int64
	Note string
}

func (w Wallet) logger(tx *sql.Tx, input WalletLog) (error) {
	_, err := tx.Exec(`
		INSERT INTO wallet_log (time, currency, action, delta, note)
		VALUES (?, ?, ?, ?, ?)
		`,
		input.Time.UTC().Format(time.RFC3339Nano),
		input.Currency,
		input.Action,
		input.Delta,
		input.Note,
	)
	if err != nil {
		err = fmt.Errorf("[ERROR] Wallet DB - logger - attempt to insert log: %w", err)
		return err
	}

	return nil
}


func (w Wallet) loggerInit(force bool) (error) {
	if force {
		_, err := w.db.Exec(`
			DROP TABLE IF EXISTS wallet_log
		`)
		if err != nil {
			err = fmt.Errorf("[ERROR] Wallet DB - loggerInit - attempt to drop table: %w", err)
			return err
		}
	}

	_, err := w.db.Exec(`
		CREATE TABLE IF NOT EXISTS wallet_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			time TEXT NOT NULL,
			currency TEXT,
			action TEXT NOT NULL,
			delta INTEGER,
			note TEXT
		)
	`)
	if err != nil {
		err = fmt.Errorf("[ERROR] Wallet DB - loggerInit - attempt to create table: %w", err)
		return err
	}

	return nil
}

func (w Wallet) LoggerShow(recent int) ([]WalletLog, error) {
	rows, err := w.db.Query(`
		SELECT time, currency, action, delta, note
		FROM wallet_log
		ORDER BY time DESC
    	LIMIT ?
	`, recent)
    if err != nil {
		err = fmt.Errorf("[ERROR] Wallet DB - LoggerShow - attempt to show recents: %w", err)
		return nil, err
    }
	defer rows.Close()

	var walletLogs []WalletLog

	for rows.Next() {
		entry := WalletLog{}
        var timeStr string

        err := rows.Scan(
            &timeStr,
            &entry.Currency,
            &entry.Action,
            &entry.Delta,
            &entry.Note,
        )
        if err != nil {
            return nil, err
        }

        entry.Time, err = time.Parse(time.RFC3339Nano, timeStr)
        if err != nil {
			err = fmt.Errorf("[ERROR] Wallet DB - LoggerShow - attempt to parse time: %w", err)
            return nil, err
        }

		walletLogs = append(walletLogs, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

    return walletLogs, nil
}