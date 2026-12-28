package postgres

import (
	"log"

	"github.com/sangtd05/ocrss/src/storage/model"
)

func (s *PostgresStorage) StorageSize() model.StorageStat {
	stat := model.StorageStat{}
	err := s.db.QueryRow(`
		select
			count(*),
			coalesce(sum(
				coalesce(octet_length(content), 0)
				+ coalesce(octet_length(media_links::text), 0)
				+ coalesce(octet_length(search::text), 0)
			), 0)
		from items`).Scan(&stat.Items, &stat.Bytes)
	if err != nil {
		log.Print(err)
		return stat
	}

	var iconBytes int64
	if err := s.db.QueryRow(`select coalesce(sum(coalesce(octet_length(icon), 0)), 0) from feeds`).Scan(&iconBytes); err != nil {
		log.Print(err)
		return stat
	}
	stat.Bytes += iconBytes
	return stat
}
