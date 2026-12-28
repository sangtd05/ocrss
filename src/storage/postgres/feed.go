package postgres

import (
	"database/sql"
	"log"

	"github.com/sangtd05/ocrss/src/storage/model"
)

func (s *PostgresStorage) CreateFeed(params model.CreateFeedParams) *model.Feed {
	title := params.Title
	if title == "" {
		title = params.FeedLink
	}
	var nextPosition int
	if err := s.db.QueryRow(`select coalesce(max(position), -1) + 1 from feeds`).Scan(&nextPosition); err != nil {
		log.Print(err)
		return nil
	}
	row := s.db.QueryRow(`
		insert into feeds (title, description, link, feed_link, folder_id, position)
		values ($1, $2, $3, $4, $5, $6)
		on conflict (feed_link) do update set folder_id = $5
		returning id, position`,
		title,
		params.Description,
		params.Link,
		params.FeedLink,
		params.FolderID,
		nextPosition,
	)

	var id int64
	var position int
	err := row.Scan(&id, &position)
	if err != nil {
		log.Print(err)
		return nil
	}
	return &model.Feed{
		Id:          id,
		Title:       title,
		Description: params.Description,
		Link:        params.Link,
		FeedLink:    params.FeedLink,
		FolderId:    params.FolderID,
		Position:    position,
	}
}

func (s *PostgresStorage) DeleteFeed(feedId int64) bool {
	result, err := s.db.Exec(`delete from feeds where id = $1`, feedId)
	if err != nil {
		log.Print(err)
		return false
	}
	nrows, err := result.RowsAffected()
	if err != nil {
		log.Print(err)
		return false
	}
	return nrows == 1
}

func (s *PostgresStorage) UpdateFeed(feedId int64, params model.UpdateFeedParams) (bool, error) {
	_, err := s.db.Exec(`
		update feeds set
			title     = coalesce($2, title),
			feed_link = coalesce($3, feed_link),
			folder_id = case when $4 then $5 else folder_id end,
			icon      = case when $6 then $7 else icon end,
			position  = coalesce($8, position)
		where id = $1
	`,
		feedId,
		params.Title,
		params.FeedLink,
		params.FolderID.Set,
		params.FolderID.Value,
		params.Icon.Set,
		params.Icon.Value,
		params.Position,
	)
	if err != nil {
		log.Print(err)
		return false, err
	}
	return true, nil
}

func (s *PostgresStorage) ListFeeds() []model.Feed {
	result := make([]model.Feed, 0)
	rows, err := s.db.Query(`
		select id, folder_id, title, description, link, feed_link, icon, position
		from feeds
		order by position, lower(title), id
	`)
	if err != nil {
		log.Print(err)
		return result
	}
	defer rows.Close()

	for rows.Next() {
		var f model.Feed
		err = rows.Scan(
			&f.Id,
			&f.FolderId,
			&f.Title,
			&f.Description,
			&f.Link,
			&f.FeedLink,
			&f.Icon,
			&f.Position,
		)
		if err != nil {
			log.Print(err)
			return result
		}
		result = append(result, f)
	}
	return result
}

func (s *PostgresStorage) GetFeed(id int64) *model.Feed {
	var f model.Feed
	err := s.db.QueryRow(`
		select
			id, folder_id, title, link, feed_link,
			icon, position
		from feeds where id = $1
	`, id).Scan(
		&f.Id, &f.FolderId, &f.Title, &f.Link, &f.FeedLink,
		&f.Icon, &f.Position,
	)
	if err != nil {
		if err != sql.ErrNoRows {
			log.Print(err)
		}
		return nil
	}
	return &f
}
