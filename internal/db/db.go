package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func New(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return db, nil
}

func migrate(db *sql.DB) error {
	var n int
	_ = db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('catches') WHERE name='lost_count'`).Scan(&n)
	if n == 0 {
		_, err := db.Exec(`ALTER TABLE catches ADD COLUMN lost_count INTEGER NOT NULL DEFAULT 0`)
		if err != nil {
			return err
		}
	}
	return nil
}
