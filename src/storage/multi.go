package storage

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"sync"

	"github.com/sangtd05/ocrss/src/storage/mysql"
)

type Multi struct {
	raw    *sql.DB
	mu     sync.Mutex
	stores map[string]*mysql.MySQLStorage
}

func NewMulti(connStr string) (*Multi, error) {
	raw, err := mysql.OpenRaw(connStr)
	if err != nil {
		return nil, err
	}
	_, err = raw.Exec(`create table if not exists ocrss_users (
		user_key varchar(191) not null primary key,
		prefix varchar(64) not null unique,
		created_at datetime(6) not null
	) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_unicode_ci`)
	if err != nil {
		raw.Close()
		return nil, err
	}
	return &Multi{raw: raw, stores: make(map[string]*mysql.MySQLStorage)}, nil
}

func (m *Multi) ForUser(userKey string) (Storage, error) {
	key := strings.TrimSpace(userKey)
	if key == "" {
		return nil, errors.New("empty user key")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if store, ok := m.stores[key]; ok {
		return store, nil
	}

	sum := sha256.Sum256([]byte(key))
	prefix := "u_" + hex.EncodeToString(sum[:8]) + "_"
	_, err := m.raw.Exec(
		`insert ignore into ocrss_users (user_key, prefix, created_at) values (?, ?, utc_timestamp(6))`,
		key, prefix,
	)
	if err != nil {
		return nil, err
	}
	if err := mysql.EnsureUserSchema(m.raw, prefix); err != nil {
		return nil, err
	}
	store := mysql.NewWithRaw(m.raw, prefix)
	m.stores[key] = store
	return store, nil
}

func (m *Multi) Users() ([]string, error) {
	rows, err := m.raw.Query(`select user_key from ocrss_users order by created_at, user_key`)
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

func (m *Multi) Close() error {
	return m.raw.Close()
}
