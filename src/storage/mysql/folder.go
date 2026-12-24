package mysql

import (
	"log"

	"github.com/sangtd05/ocrss/src/storage/model"
)

func (s *MySQLStorage) CreateFolder(title string) *model.Folder {
	expanded := true
	var nextPosition int
	if err := s.db.QueryRow(`select coalesce(max(position), -1) + 1 from folders`).Scan(&nextPosition); err != nil {
		log.Print(err)
		return nil
	}
	result, err := s.db.Exec(`
		insert into folders (title, is_expanded, position) values (?, ?, ?)
		on duplicate key update
			id = LAST_INSERT_ID(id),
			title = VALUES(title)`,
		title,
		expanded,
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
	if err := s.db.QueryRow(`select position from folders where id = ?`, id).Scan(&position); err != nil {
		log.Print(err)
		return nil
	}
	return &model.Folder{Id: id, Title: title, IsExpanded: expanded, Position: position}
}

func (s *MySQLStorage) DeleteFolder(folderId int64) bool {
	_, err := s.db.Exec(`delete from folders where id = ?`, folderId)
	if err != nil {
		log.Print(err)
	}
	return err == nil
}

func (s *MySQLStorage) UpdateFolder(folderId int64, params model.UpdateFolderParams) (bool, error) {
	_, err := s.db.Exec(`
		update folders set
			title       = coalesce(?, title),
			is_expanded = coalesce(?, is_expanded),
			position    = coalesce(?, position)
		where id = ?
	`,
		params.Title,
		params.IsExpanded,
		params.Position,
		folderId,
	)
	if err != nil {
		log.Print(err)
		return false, err
	}
	return true, nil
}

func (s *MySQLStorage) ListFolders() []model.Folder {
	result := make([]model.Folder, 0)
	rows, err := s.db.Query(`
		select id, title, is_expanded, position
		from folders
		order by position, lower(title), id
	`)
	if err != nil {
		log.Print(err)
		return result
	}
	defer rows.Close()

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
