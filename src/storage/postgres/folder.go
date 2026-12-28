package postgres

import (
	"log"

	"github.com/sangtd05/ocrss/src/storage/model"
)

func (s *PostgresStorage) CreateFolder(title string) *model.Folder {
	expanded := true
	var nextPosition int
	if err := s.db.QueryRow(`select coalesce(max(position), -1) + 1 from folders`).Scan(&nextPosition); err != nil {
		log.Print(err)
		return nil
	}
	row := s.db.QueryRow(`
		insert into folders (title, is_expanded, position) values ($1, $2, $3)
		on conflict (title) do update set title = $1
		returning id, position`,
		title,
		expanded,
		nextPosition,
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

func (s *PostgresStorage) DeleteFolder(folderId int64) bool {
	_, err := s.db.Exec(`delete from folders where id = $1`, folderId)
	if err != nil {
		log.Print(err)
	}
	return err == nil
}

func (s *PostgresStorage) UpdateFolder(folderId int64, params model.UpdateFolderParams) (bool, error) {
	_, err := s.db.Exec(`
		update folders set
			title       = coalesce($2, title),
			is_expanded = coalesce($3, is_expanded),
			position    = coalesce($4, position)
		where id = $1
	`,
		folderId,
		params.Title,
		params.IsExpanded,
		params.Position,
	)
	if err != nil {
		log.Print(err)
		return false, err
	}
	return true, nil
}

func (s *PostgresStorage) ListFolders() []model.Folder {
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
