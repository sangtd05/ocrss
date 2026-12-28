package postgres

import (
	"context"
	"database/sql"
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
