package postgres

import (
	"database/sql"
	"fmt"
	"log"
)

type migrationDB interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
}

func schemaStatements(prefix string) []string {
	t := func(name string) string { return prefix + name }
	return []string{
		fmt.Sprintf(`create table if not exists %s (
			id          bigserial primary key,
			title       text not null,
			is_expanded boolean not null default false,
			position    integer not null default 0
		)`, t("folders")),
		fmt.Sprintf(`create unique index if not exists %s on %s(title)`, t("idx_folder_title"), t("folders")),

		fmt.Sprintf(`create table if not exists %s (
			id          bigserial primary key,
			folder_id   bigint references %s(id) on delete set null,
			title       text not null,
			description text,
			link        text,
			feed_link   text not null,
			icon        bytea,
			position    integer not null default 0
		)`, t("feeds"), t("folders")),
		fmt.Sprintf(`create index if not exists %s on %s(folder_id)`, t("idx_feed_folder_id"), t("feeds")),
		fmt.Sprintf(`create unique index if not exists %s on %s(feed_link)`, t("idx_feed_feed_link"), t("feeds")),

		fmt.Sprintf(`create table if not exists %s (
			id           bigserial primary key,
			guid         text not null,
			feed_id      bigint not null references %s(id) on delete cascade,
			title        text,
			link         text,
			content      text,
			date         timestamptz,
			date_arrived timestamptz,
			last_arrived timestamptz,
			status       integer,
			media_links  jsonb,
			search       tsvector
		)`, t("items"), t("feeds")),
		fmt.Sprintf(`create index if not exists %s on %s(feed_id)`, t("idx_item_feed_id"), t("items")),
		fmt.Sprintf(`create index if not exists %s on %s(date, id, status)`, t("idx_item__date_id_status"), t("items")),
		fmt.Sprintf(`create unique index if not exists %s on %s(feed_id, guid)`, t("idx_item_guid"), t("items")),
		fmt.Sprintf(`create index if not exists %s on %s using gin(search)`, t("idx_item_search"), t("items")),

		fmt.Sprintf(`create table if not exists %s (
			key text primary key,
			val jsonb
		)`, t("settings")),

		fmt.Sprintf(`create table if not exists %s (
			feed_id        bigint primary key references %s(id) on delete cascade,
			last_refreshed timestamptz not null default '1970-01-01 00:00:00+00',
			last_error     text not null default '',
			http_lmod      text not null default '',
			http_etag      text not null default ''
		)`, t("feed_states"), t("feeds")),
	}
}

func migrate(db *sql.DB) error {
	if _, err := db.Exec(
		`create table if not exists schema_version (version bigint primary key)`,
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

	const maxVersion = int64(1)
	if version >= maxVersion {
		return nil
	}

	log.Printf("db version is %d. migrating to %d", version, maxVersion)

	for _, stmt := range schemaStatements("") {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("migration 1: %w", err)
		}
	}
	if _, err := db.Exec(
		`insert into schema_version (version) values ($1) on conflict do nothing`, maxVersion,
	); err != nil {
		return fmt.Errorf("migration 1 record version: %w", err)
	}
	log.Printf("[migration:%d] done", maxVersion)
	return nil
}
