package main

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // driver SQLite en Go puro (no necesita CGO)
)

const schema = `
CREATE TABLE IF NOT EXISTS orders (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id    INTEGER NOT NULL,
	product_id INTEGER NOT NULL,
	quantity   INTEGER NOT NULL CHECK (quantity > 0),
	total      REAL    NOT NULL CHECK (total >= 0),
	status     TEXT    NOT NULL DEFAULT 'pending',
	created_at TEXT    NOT NULL
);`

// openDB abre (o crea) la base de datos SQLite y asegura que exista la tabla.
func openDB(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	// SQLite admite una sola escritura a la vez: una conexión evita "database is locked"
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return db, nil
}
