package wallet

import (
	"log"
	"time"
    "database/sql"
    _ "modernc.org/sqlite"
)

type walletLog struct {
	time time.Time
	action string
	currency string
	delta int
	note string
}

func (w Wallet) logger(tx *sql.Tx, input walletLog) (error) {
	_, err := tx.Exec(`
		INSERT INTO wallet_log (time, action, currency, delta, note)
		VALUES (?, ?, ?, ?, ?)
		`,
		input.time.UTC().Format(time.RFC3339Nano),
		input.action,
		input.currency,
		input.delta,
		input.note,
	)
	return err
}


func (w Wallet) loggerInit(force bool) (error) {
	if force {
		_, err := w.db.Exec(`
			DROP TABLE IF EXISTS wallet_log
		`)
		if err != nil {
			log.Printf("", err)
			return err
		}
	}

	_, err := w.db.Exec(`
		CREATE TABLE IF NOT EXISTS wallet_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			time TEXT NOT NULL,
			action TEXT NOT NULL,
			currency TEXT,
			delta INTEGER,
			note TEXT
		)
	`)
	if err != nil {
		log.Printf("", err)
		return err
	}

	return nil
}

func (w Wallet) LoggerShow(recent int) ([]walletLog, error) {
	rows, err := w.db.Query(`
		SELECT time, action, currency, delta, note
		FROM wallet_log
		ORDER BY time DESC
    	LIMIT ?
	`, recent)
    if err != nil {
        log.Printf("", err)
		return nil, err
    }
	defer rows.Close()


	var walletLogs []walletLog

	for rows.Next() {
		entry := walletLog{}
        var timeStr string

        err := rows.Scan(
            &timeStr,
            &entry.action,
            &entry.currency,
            &entry.delta,
            &entry.note,
        )
        if err != nil {
            return nil, err
        }

        entry.time, err = time.Parse(time.RFC3339Nano, timeStr)
        if err != nil {
            return nil, err
        }

		walletLogs = append(walletLogs, entry)
	}

    return walletLogs, err
}