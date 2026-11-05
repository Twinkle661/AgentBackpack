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
