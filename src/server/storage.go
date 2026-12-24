package server

import (
	"log"
	"net/http"
	"strings"

	"github.com/sangtd05/ocrss/src/storage"
)

type StorageProvider interface {
	GetStorage(r *http.Request) storage.Storage
}

type localStorage struct {
	storage storage.Storage
}

func NewLocalStorage(db storage.Storage) StorageProvider {
	return &localStorage{storage: db}
}

func (s *localStorage) GetStorage(r *http.Request) storage.Storage {
	return s.storage
}

type multiStorage struct {
	multi *storage.Multi
}

func NewMultiStorageProvider(multi *storage.Multi) StorageProvider {
	return &multiStorage{multi: multi}
}

func (s *multiStorage) GetStorage(r *http.Request) storage.Storage {
	key := strings.TrimSpace(r.Header.Get("X-Remote-User"))
	if key == "" {
		log.Print("missing X-Remote-User header")
		panic("missing X-Remote-User header")
	}
	store, err := s.multi.ForUser(key)
	if err != nil {
		log.Printf("failed to open storage for user %q: %s", key, err)
		panic(err)
	}
	return store
}
