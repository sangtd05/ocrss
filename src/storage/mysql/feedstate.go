package mysql

import (
	"database/sql"

	"github.com/sangtd05/ocrss/src/storage/model"
)

func (s *MySQLStorage) ListFeedStates() ([]model.FeedState, error) {
	rows, err := s.db.Query(`
		select
			feed_id
			, last_refreshed
			, last_error
			, http_lmod
			, http_etag
		from feed_states
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	states := make([]model.FeedState, 0)
	for rows.Next() {
		var state model.FeedState
		err := rows.Scan(
			&state.FeedID,
			&state.LastRefreshed,
			&state.LastError,
			&state.HTTPLastModified,
			&state.HTTPEtag,
		)
		if err != nil {
			return nil, err
		}
		states = append(states, state)
	}
	return states, nil
}

func (s *MySQLStorage) GetFeedState(feedID int64) (*model.FeedState, error) {
	var state model.FeedState
	err := s.db.QueryRow(`
		select
			feed_id
			, last_refreshed
			, last_error
			, http_lmod
			, http_etag
		from feed_states where feed_id = ?
	`, feedID).Scan(
		&state.FeedID,
		&state.LastRefreshed,
		&state.LastError,
		&state.HTTPLastModified,
		&state.HTTPEtag,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &state, nil
}

func (s *MySQLStorage) UpdateFeedState(feedID int64, params model.UpdateFeedStateParams) (bool, error) {
	_, err := s.db.Exec(`
		insert into feed_states (
			feed_id
			, last_refreshed
			, last_error
			, http_lmod
			, http_etag
		)
		values (
			?
			, coalesce(?, '1970-01-01 00:00:00.000000')
			, coalesce(?, '')
			, coalesce(?, '')
			, coalesce(?, '')
		)
		on duplicate key update
			last_refreshed = coalesce(?, last_refreshed),
			last_error     = coalesce(?, last_error),
			http_lmod      = coalesce(?, http_lmod),
			http_etag      = coalesce(?, http_etag)
	`,
		feedID,
		params.LastRefreshed,
		params.LastError,
		params.HTTPLastModified,
		params.HTTPEtag,
		params.LastRefreshed,
		params.LastError,
		params.HTTPLastModified,
		params.HTTPEtag,
	)
	if err != nil {
		return false, err
	}
	return true, nil
}
