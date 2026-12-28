package sqlite

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Multi struct {
	dir      string
	registry *sql.DB
	mu       sync.Mutex
	stores   map[string]*SQLiteStorage
}

func NewMulti(dir string) (*Multi, error) {
	if dir == "" {
		return nil, fmt.Errorf("sqlite directory is required")
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	registry, err := OpenRaw(filepath.Join(dir, "ocrss.db"))
	if err != nil {
		return nil, err
	}
	if _, err := registry.Exec(`create table if not exists ocrss_users (
		user_key   text not null primary key,
		prefix     text not null unique,
		created_at datetime not null default '1970-01-01 00:00:00.000000000+00:00'
	)`); err != nil {
		registry.Close()
		return nil, err
	}
	return &Multi{
		dir:      dir,
		registry: registry,
		stores:   make(map[string]*SQLiteStorage),
	}, nil
}

func (m *Multi) Register(userKey, prefix string) error {
	_, err := m.registry.Exec(
		`insert or ignore into ocrss_users (user_key, prefix, created_at) values (?, ?, ?)`,
		userKey, prefix, sqliteTime(time.Now()),
	)
	return err
}

func (m *Multi) ForUser(prefix string) (*SQLiteStorage, error) {
	if prefix == "" {
		return nil, fmt.Errorf("user schema prefix is required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if store, ok := m.stores[prefix]; ok {
		return store, nil
	}
	store, err := New(filepath.Join(m.dir, prefix+"db"))
	if err != nil {
		return nil, err
	}
	m.stores[prefix] = store
	return store, nil
}

func (m *Multi) Users() ([]string, error) {
	rows, err := m.registry.Query(`select user_key from ocrss_users order by created_at, user_key`)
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
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, store := range m.stores {
		store.Close()
	}
	m.stores = make(map[string]*SQLiteStorage)
	return m.registry.Close()
}
