package sqlite

import (
	"database/sql"
	"log"

	"github.com/sangtd05/ocrss/src/storage/model"
)

func (s *SQLiteStorage) CreateFolder(title string) *model.Folder {
	expanded := true
	var nextPosition int
	if err := s.db.QueryRow(`select coalesce(max(position), -1) + 1 from folders`).Scan(&nextPosition); err != nil {
		log.Print(err)
		return nil
	}
	row := s.db.QueryRow(`
		insert into folders (title, is_expanded, position) values (:title, :is_expanded, :position)
		on conflict (title) do update set title = :title
		returning id, position`,
		sql.Named("title", title),
		sql.Named("is_expanded", expanded),
		sql.Named("position", nextPosition),
	)
	var id int64
	var position int
	err := row.Scan(&id, &position)

	if err != nil {
		log.Print(err)
		return nil
	}
	return &model.Folder{Id: id, Title: title, IsExpanded: expanded, Position: position}
}

func (s *SQLiteStorage) DeleteFolder(folderId int64) bool {
	_, err := s.db.Exec(`delete from folders where id = :id`, sql.Named("id", folderId))
	if err != nil {
		log.Print(err)
	}
	return err == nil
}

func (s *SQLiteStorage) UpdateFolder(folderId int64, params model.UpdateFolderParams) (bool, error) {
	_, err := s.db.Exec(`
		update folders set
			title       = coalesce(:title, title),
			is_expanded = coalesce(:is_expanded, is_expanded),
			position    = coalesce(:position, position)
		where id = :id
	`,
		sql.Named("id", folderId),
		sql.Named("title", params.Title),
		sql.Named("is_expanded", params.IsExpanded),
		sql.Named("position", params.Position),
	)
	if err != nil {
		log.Print(err)
		return false, err
	}
	return true, nil
}

func (s *SQLiteStorage) ListFolders() []model.Folder {
	result := make([]model.Folder, 0)
	rows, err := s.db.Query(`
		select id, title, is_expanded, position
		from folders
		order by position, title collate nocase, id
	`)
	if err != nil {
		log.Print(err)
		return result
	}
	for rows.Next() {
		var f model.Folder
		err = rows.Scan(&f.Id, &f.Title, &f.IsExpanded, &f.Position)
		if err != nil {
			log.Print(err)
			return result
		}
		result = append(result, f)
	}
	return result
}
