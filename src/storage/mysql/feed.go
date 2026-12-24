package mysql

import (
	"database/sql"
	"log"

	"github.com/sangtd05/ocrss/src/storage/model"
)

func (s *MySQLStorage) CreateFeed(params model.CreateFeedParams) *model.Feed {
	title := params.Title
	if title == "" {
		title = params.FeedLink
	}
	var nextPosition int
	if err := s.db.QueryRow(`select coalesce(max(position), -1) + 1 from feeds`).Scan(&nextPosition); err != nil {
		log.Print(err)
		return nil
	}
	result, err := s.db.Exec(`
		insert into feeds (title, description, link, feed_link, folder_id, position)
		values (?, ?, ?, ?, ?, ?)
		on duplicate key update
			id = LAST_INSERT_ID(id),
			folder_id = VALUES(folder_id)`,
		title,
		params.Description,
		params.Link,
		params.FeedLink,
		params.FolderID,
		nextPosition,
	)
	if err != nil {
		log.Print(err)
		return nil
	}
	id, err := result.LastInsertId()
	if err != nil {
		log.Print(err)
		return nil
	}
	var position int
	if err := s.db.QueryRow(`select position from feeds where id = ?`, id).Scan(&position); err != nil {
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

func (s *MySQLStorage) DeleteFeed(feedId int64) bool {
	result, err := s.db.Exec(`delete from feeds where id = ?`, feedId)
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

func (s *MySQLStorage) UpdateFeed(feedId int64, params model.UpdateFeedParams) (bool, error) {
	_, err := s.db.Exec(`
		update feeds set
			title     = coalesce(?, title),
			feed_link = coalesce(?, feed_link),
			folder_id = case when ? then ? else folder_id end,
			icon      = case when ? then ? else icon end,
			position  = coalesce(?, position)
		where id = ?
	`,
		params.Title,
		params.FeedLink,
		params.FolderID.Set,
		params.FolderID.Value,
		params.Icon.Set,
		params.Icon.Value,
		params.Position,
		feedId,
	)
	if err != nil {
		log.Print(err)
		return false, err
	}
	return true, nil
}

func (s *MySQLStorage) ListFeeds() []model.Feed {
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

func (s *MySQLStorage) GetFeed(id int64) *model.Feed {
	var f model.Feed
	err := s.db.QueryRow(`
		select
			id, folder_id, title, link, feed_link,
			icon, position
		from feeds where id = ?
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
