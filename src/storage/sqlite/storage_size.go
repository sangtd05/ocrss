package sqlite

import (
	"log"

	"github.com/sangtd05/ocrss/src/storage/model"
)

func (s *SQLiteStorage) StorageSize() model.StorageStat {
	stat := model.StorageStat{}
	err := s.db.QueryRow(`
		select
			count(*),
			coalesce(sum(
				coalesce(length(cast(content as blob)), 0)
				+ coalesce(length(cast(media_links as blob)), 0)
			), 0)
		from items`).Scan(&stat.Items, &stat.Bytes)
	if err != nil {
		log.Print(err)
		return stat
	}

	var iconBytes int64
	if err := s.db.QueryRow(`select coalesce(sum(coalesce(length(cast(icon as blob)), 0)), 0) from feeds`).Scan(&iconBytes); err != nil {
		log.Print(err)
		return stat
	}
	stat.Bytes += iconBytes
	return stat
}
