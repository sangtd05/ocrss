package worker

import (
	"context"
	"errors"
	"time"

	"github.com/sangtd05/ocrss/src/client"
	"github.com/sangtd05/ocrss/src/storage"
	"github.com/sangtd05/ocrss/src/storage/model"
)

type feedIDContextKey struct{}
type feedStoreContextKey struct{}

func contextSetFeedID(ctx context.Context, feedID int64) context.Context {
	return context.WithValue(ctx, feedIDContextKey{}, feedID)
}

func contextSetStore(ctx context.Context, store storage.Storage) context.Context {
	return context.WithValue(ctx, feedStoreContextKey{}, store)
}

func contextGetStore(ctx context.Context) (storage.Storage, error) {
	store, ok := ctx.Value(feedStoreContextKey{}).(storage.Storage)
	if !ok || store == nil {
		return nil, errors.New("feed store missing from context")
	}
	return store, nil
}

func contextGetFeedID(ctx context.Context) (int64, error) {
	feedID, ok := ctx.Value(feedIDContextKey{}).(int64)
	if !ok {
		return 0, errors.New("feed id missing from context")
	}
	return feedID, nil
}

type feedStateStore struct {
	db storage.Storage
}

func NewFeedStateStore(db storage.Storage) client.StateStore {
	return &feedStateStore{db: db}
}

func NewMultiFeedStateStore() client.StateStore {
	return &feedStateStore{}
}

func (s *feedStateStore) target(ctx context.Context) (storage.Storage, error) {
	if s.db != nil {
		return s.db, nil
	}
	return contextGetStore(ctx)
}

func (s *feedStateStore) Get(ctx context.Context) (client.State, error) {
	feedID, err := contextGetFeedID(ctx)
	if err != nil {
		return client.State{}, err
	}
	store, err := s.target(ctx)
	if err != nil {
		return client.State{}, err
	}
	state, err := store.GetFeedState(feedID)
	if err != nil {
		return client.State{}, err
	}
	if state == nil {
		return client.State{}, nil
	}
	return client.State{
		ETag:         state.HTTPEtag,
		LastModified: state.HTTPLastModified,
	}, nil
}

func (s *feedStateStore) Put(ctx context.Context, state client.State) error {
	feedID, err := contextGetFeedID(ctx)
	if err != nil {
		return err
	}
	store, err := s.target(ctx)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	_, err = store.UpdateFeedState(feedID, model.UpdateFeedStateParams{
		HTTPLastModified: &state.LastModified,
		HTTPEtag:         &state.ETag,
		LastRefreshed:    &now,
	})
	return err
}
