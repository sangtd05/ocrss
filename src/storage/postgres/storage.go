package postgres

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

type PostgresStorage struct {
	db *prefixDB
}

func OpenRaw(connStr string) (*sql.DB, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func New(connStr string) (*PostgresStorage, error) {
	db, err := OpenRaw(connStr)
	if err != nil {
		return nil, err
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}

	log.Print("connected to postgres")
	return &PostgresStorage{db: newPrefixDB(db, "")}, nil
}

func NewWithRaw(raw *sql.DB, prefix string) *PostgresStorage {
	return &PostgresStorage{db: newPrefixDB(raw, prefix)}
}

func (s *PostgresStorage) Close() error {
	return s.db.Close()
}
