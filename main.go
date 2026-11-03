package main


import (
    "database/sql"
    _ "modernc.org/sqlite"
)

db, err := sql.Open("sqlite", "./data/data.db")
if err != nil {
    return err
}
defer db.Close()

// Items

type items struct {
	name string
	count int
	note string
}

// Hotbar

type Hotbar [5]items

// Inventory

type Inventory []items
