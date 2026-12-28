package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
)

type prefixDB struct {
	db     *sql.DB
	prefix string
	re     *regexp.Regexp
}

func newPrefixDB(db *sql.DB, prefix string) *prefixDB {
	return &prefixDB{
		db:     db,
		prefix: prefix,
		re:     regexp.MustCompile(`\b(feed_states|folders|feeds|items|settings)\b`),
	}
}

func (p *prefixDB) rewrite(query string) string {
	if p.prefix == "" {
		return query
	}
	return p.re.ReplaceAllStringFunc(query, func(name string) string {
		return p.prefix + name
	})
}

func (p *prefixDB) Exec(query string, args ...any) (sql.Result, error) {
	return p.db.ExecContext(context.Background(), p.rewrite(query), args...)
}

func (p *prefixDB) Query(query string, args ...any) (*sql.Rows, error) {
	return p.db.QueryContext(context.Background(), p.rewrite(query), args...)
}

func (p *prefixDB) QueryRow(query string, args ...any) *sql.Row {
	return p.db.QueryRowContext(context.Background(), p.rewrite(query), args...)
}

func (p *prefixDB) Begin() (*prefixTx, error) {
	tx, err := p.db.Begin()
	if err != nil {
		return nil, err
	}
	return &prefixTx{tx: tx, db: p}, nil
}

func (p *prefixDB) Close() error {
	if p.prefix != "" {
		return nil
	}
	return p.db.Close()
}

type prefixTx struct {
	tx *sql.Tx
	db *prefixDB
}

func (t *prefixTx) Exec(query string, args ...any) (sql.Result, error) {
	return t.tx.ExecContext(context.Background(), t.db.rewrite(query), args...)
}

func (t *prefixTx) Query(query string, args ...any) (*sql.Rows, error) {
	return t.tx.QueryContext(context.Background(), t.db.rewrite(query), args...)
}

func (t *prefixTx) QueryRow(query string, args ...any) *sql.Row {
	return t.tx.QueryRowContext(context.Background(), t.db.rewrite(query), args...)
}

func (t *prefixTx) Commit() error {
	return t.tx.Commit()
}

func (t *prefixTx) Rollback() error {
	return t.tx.Rollback()
}

func OpenRaw(connStr string) (*sql.DB, error) {
	dsn, err := parseDataSource(connStr)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func NewWithRaw(raw *sql.DB, prefix string) *MySQLStorage {
	return &MySQLStorage{db: newPrefixDB(raw, prefix)}
}

func EnsureRegistry(raw *sql.DB) error {
	_, err := raw.Exec(`create table if not exists ocrss_users (
		user_key varchar(191) not null primary key,
		prefix varchar(64) not null unique,
		created_at datetime(6) not null
	) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_unicode_ci`)
	return err
}

func RegisterUser(raw *sql.DB, userKey, prefix string) error {
	_, err := raw.Exec(
		`insert ignore into ocrss_users (user_key, prefix, created_at) values (?, ?, utc_timestamp(6))`,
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
		`select count(*) from information_schema.tables where table_schema = database() and table_name = ?`,
		prefix+"feeds",
	).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	db := newPrefixDB(raw, prefix)
	if err := m01_initial(db); err != nil {
		return err
	}
	if err := m02_add_sort_position(db); err != nil {
		return err
	}
	return nil
}
