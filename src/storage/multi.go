package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/sangtd05/ocrss/src/storage/mysql"
	"github.com/sangtd05/ocrss/src/storage/postgres"
	"github.com/sangtd05/ocrss/src/storage/sqlite"
)

type Multi struct {
	mu       sync.Mutex
	stores   map[string]Storage
	register func(userKey, prefix string) error
	forUser  func(prefix string) (Storage, error)
	users    func() ([]string, error)
	closeFn  func() error
}

func newTenantMulti(
	register func(userKey, prefix string) error,
	forUser func(prefix string) (Storage, error),
	users func() ([]string, error),
	closeFn func() error,
) *Multi {
	return &Multi{
		stores:   make(map[string]Storage),
		register: register,
		forUser:  forUser,
		users:    users,
		closeFn:  closeFn,
	}
}

func sqliteDirectory(connStr string) (string, error) {
	u, err := url.Parse(connStr)
	if err != nil {
		return "", err
	}
	if u.Opaque != "" {
		return u.Opaque, nil
	}
	return u.Path, nil
}

func NewMulti(connStr string) (*Multi, error) {
	u, err := url.Parse(connStr)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}

	switch strings.ToLower(u.Scheme) {
	case "mysql", "mariadb":
		raw, err := mysql.OpenRaw(connStr)
		if err != nil {
			return nil, err
		}
		if err := mysql.EnsureRegistry(raw); err != nil {
			raw.Close()
			return nil, err
		}
		return newTenantMulti(
			func(userKey, prefix string) error { return mysql.RegisterUser(raw, userKey, prefix) },
			func(prefix string) (Storage, error) {
				if err := mysql.EnsureUserSchema(raw, prefix); err != nil {
					return nil, err
				}
				return mysql.NewWithRaw(raw, prefix), nil
			},
			func() ([]string, error) { return mysql.UserKeys(raw) },
			raw.Close,
		), nil

	case "postgres", "postgresql":
		raw, err := postgres.OpenRaw(connStr)
		if err != nil {
			return nil, err
		}
		if err := postgres.EnsureRegistry(raw); err != nil {
			raw.Close()
			return nil, err
		}
		return newTenantMulti(
			func(userKey, prefix string) error { return postgres.RegisterUser(raw, userKey, prefix) },
			func(prefix string) (Storage, error) {
				if err := postgres.EnsureUserSchema(raw, prefix); err != nil {
					return nil, err
				}
				return postgres.NewWithRaw(raw, prefix), nil
			},
			func() ([]string, error) { return postgres.UserKeys(raw) },
			raw.Close,
		), nil

	case "sqlite":
		dir, err := sqliteDirectory(connStr)
		if err != nil {
			return nil, err
		}
		if dir == "" {
			return nil, errors.New("sqlite directory is required: sqlite:///path/to/dir")
		}
		multi, err := sqlite.NewMulti(dir)
		if err != nil {
			return nil, err
		}
		return newTenantMulti(
			multi.Register,
			func(prefix string) (Storage, error) {
				store, err := multi.ForUser(prefix)
				if err != nil {
					return nil, err
				}
				return store, nil
			},
			multi.Users,
			multi.Close,
		), nil
	}

	return nil, fmt.Errorf("unsupported database url: use mysql://, postgres:// or sqlite://")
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
	if err := m.register(key, prefix); err != nil {
		return nil, err
	}
	store, err := m.forUser(prefix)
	if err != nil {
		return nil, err
	}
	m.stores[key] = store
	return store, nil
}

func (m *Multi) Users() ([]string, error) {
	return m.users()
}

func (m *Multi) Close() error {
	m.mu.Lock()
	stores := make([]Storage, 0, len(m.stores))
	for _, store := range m.stores {
		stores = append(stores, store)
	}
	m.stores = make(map[string]Storage)
	m.mu.Unlock()

	for _, store := range stores {
		if err := store.Close(); err != nil {
			return err
		}
	}
	return m.closeFn()
}
