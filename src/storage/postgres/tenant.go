package postgres

import (
	"database/sql"
	"fmt"
)

func EnsureRegistry(raw *sql.DB) error {
	_, err := raw.Exec(`create table if not exists ocrss_users (
		user_key   text not null primary key,
		prefix     text not null unique,
		created_at timestamptz not null default now()
	)`)
	return err
}

func RegisterUser(raw *sql.DB, userKey, prefix string) error {
	_, err := raw.Exec(
		`insert into ocrss_users (user_key, prefix) values ($1, $2) on conflict (user_key) do nothing`,
		userKey, prefix,
	)
	return err
}

func UserKeys(raw *sql.DB) ([]string, error) {
	rows, err := raw.Query(`select user_key from ocrss_users order by created_at, user_key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var keys []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, rows.Err()
}

func EnsureUserSchema(raw *sql.DB, prefix string) error {
	if prefix == "" {
		return fmt.Errorf("user schema prefix is required")
	}
	var count int
	err := raw.QueryRow(
		`select count(*) from information_schema.tables where table_schema = current_schema() and table_name = $1`,
		prefix+"feeds",
	).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	for _, stmt := range schemaStatements(prefix) {
		if _, err := raw.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
