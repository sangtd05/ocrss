package mysql

import (
	"database/sql"
	"fmt"
	"log"
)

type migrationDB interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
}

var migrations = []func(migrationDB) error{
	m01_initial,
	m02_add_sort_position,
}

var maxVersion = int64(len(migrations))

func migrate(db *sql.DB) error {
	if _, err := db.Exec(
		`create table if not exists schema_version (
			version bigint not null primary key
		) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_unicode_ci`,
	); err != nil {
		return fmt.Errorf("create schema_version table: %w", err)
	}

	var version int64
	err := db.QueryRow(
		`select coalesce(max(version), 0) from schema_version`,
	).Scan(&version)
	if err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}

	if version >= maxVersion {
		return nil
	}

	log.Printf("db version is %d. migrating to %d", version, maxVersion)

	for v := version + 1; v <= maxVersion; v++ {
		log.Printf("[migration:%d] starting", v)

		if err := migrations[v-1](db); err != nil {
			return fmt.Errorf("migration %d: %w", v, err)
		}

		if _, err := db.Exec(
			`insert ignore into schema_version (version) values (?)`, v,
		); err != nil {
			return fmt.Errorf("migration %d record version: %w", v, err)
		}

		log.Printf("[migration:%d] done", v)
	}
	return nil
}

func m01_initial(db migrationDB) error {
	statements := []string{
		`create table if not exists folders (
			id          bigint not null auto_increment primary key,
			title       varchar(255) not null,
			is_expanded boolean not null default false,
			unique key idx_folder_title (title)
		) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_unicode_ci`,

		`create table if not exists feeds (
			id          bigint not null auto_increment primary key,
			folder_id   bigint null,
			title       varchar(512) not null,
			description text,
			link        text,
			feed_link   varchar(512) not null,
			icon        longblob,
			unique key idx_feed_feed_link (feed_link),
			key idx_feed_folder_id (folder_id),
			foreign key (folder_id)
				references folders(id) on delete set null
		) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_unicode_ci`,

		`create table if not exists items (
			id           bigint not null auto_increment primary key,
			guid         varchar(512) not null,
			feed_id      bigint not null,
			title        text,
			link         text,
			content      mediumtext,
			date         datetime(6),
			date_arrived datetime(6),
			last_arrived datetime(6),
			status       int,
			media_links  json,
			search       text,
			unique key idx_item_guid (feed_id, guid),
			key idx_item_feed_id (feed_id),
			key idx_item__date_id_status (date, id, status),
			foreign key (feed_id)
				references feeds(id) on delete cascade
		) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_unicode_ci`,

		"create table if not exists settings (`key` varchar(191) not null primary key, val json) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_unicode_ci",

		`create table if not exists feed_states (
			feed_id        bigint not null primary key,
			last_refreshed datetime(6) not null default '1970-01-01 00:00:00.000000',
			last_error     text not null,
			http_lmod      text not null,
			http_etag      text not null,
			foreign key (feed_id)
				references feeds(id) on delete cascade
		) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_unicode_ci`,
	}

	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func m02_add_sort_position(db migrationDB) error {
	for _, stmt := range []string{
		`alter table folders add column position int not null default 0`,
		`alter table feeds add column position int not null default 0`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}

	rows, err := db.Query(`select id from folders order by lower(title), id`)
	if err != nil {
		return err
	}
	var folderIds []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		folderIds = append(folderIds, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for i, id := range folderIds {
		if _, err := db.Exec(`update folders set position = ? where id = ?`, i, id); err != nil {
			return err
		}
	}

	rows, err = db.Query(`select id from feeds order by coalesce(folder_id, 0), lower(title), id`)
	if err != nil {
		return err
	}
	var feedIds []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		feedIds = append(feedIds, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for i, id := range feedIds {
		if _, err := db.Exec(`update feeds set position = ? where id = ?`, i, id); err != nil {
			return err
		}
	}
	return nil
}
