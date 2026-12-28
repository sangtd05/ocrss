package sqlite

import (
	"database/sql"
	"database/sql/driver"
	"log"
	"strings"
	"time"

	sqlite "modernc.org/sqlite"

	"github.com/sangtd05/ocrss/src/content/htmlutil"
)

func init() {
	sqlite.MustRegisterDeterministicScalarFunction("strip_html", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		if len(args) == 0 || args[0] == nil {
			return "", nil
		}
		switch v := args[0].(type) {
		case string:
			return htmlutil.ExtractText(v), nil
		case []byte:
			return htmlutil.ExtractText(string(v)), nil
		default:
			return "", nil
		}
	})
}

type SQLiteStorage struct {
	db *sql.DB
}

func sqliteTime(t time.Time) string {
	if t.IsZero() || t.Year() < 1000 || t.Year() > 9999 {
		t = time.Unix(0, 0)
	}
	return t.UTC().Format("2006-01-02 15:04:05.000000000+00:00")
}

func dsnFor(path string) string {
	const params = "_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)"
	if path == ":memory:" {
		return "file::memory:?cache=shared&" + params
	}
	if strings.HasPrefix(path, "file:") {
		if strings.Contains(path, "?") {
			return path + "&" + params
		}
		return path + "?" + params
	}
	return "file:" + path + "?" + params
}

func OpenRaw(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsnFor(path))
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func New(path string) (*SQLiteStorage, error) {
	db, err := OpenRaw(path)
	if err != nil {
		return nil, err
	}
	if err := ensureSchema(db); err != nil {
		db.Close()
		return nil, err
	}
	return &SQLiteStorage{db: db}, nil
}

func (s *SQLiteStorage) Close() error {
	return s.db.Close()
}

var schemaStatements = []string{
	`create table if not exists folders (
		id          integer primary key autoincrement,
		title       text not null,
		is_expanded boolean not null default false,
		position    integer not null default 0
	)`,
	`create unique index if not exists idx_folder_title on folders(title)`,

	`create table if not exists feeds (
		id          integer primary key autoincrement,
		folder_id   references folders(id) on delete set null,
		title       text not null,
		description text,
		link        text,
		feed_link   text not null,
		icon        blob,
		position    integer not null default 0
	)`,
	`create index if not exists idx_feed_folder_id on feeds(folder_id)`,
	`create unique index if not exists idx_feed_feed_link on feeds(feed_link)`,

	`create table if not exists items (
		id           integer primary key autoincrement,
		guid         text not null,
		feed_id      references feeds(id) on delete cascade,
		title        text,
		link         text,
		content      text,
		date         datetime,
		date_arrived datetime,
		last_arrived datetime,
		status       integer,
		media_links  json
	)`,
	`create index if not exists idx_item_feed_id on items(feed_id)`,
	`create index if not exists idx_item__date_id_status on items(date, id, status)`,
	`create unique index if not exists idx_item_guid on items(feed_id, guid)`,

	`create table if not exists settings (
		key text primary key,
		val blob
	)`,

	`create table if not exists feed_states (
		feed_id        references feeds(id) on delete cascade unique,
		last_refreshed datetime not null default '1970-01-01 00:00:00.000000000+00:00',
		last_error     text not null default '',
		http_lmod      text not null default '',
		http_etag      text not null default ''
	)`,

	`create virtual table if not exists search using fts5(
		title, content,
		content='items',
		content_rowid='id',
		tokenize='unicode61'
	)`,
	`create trigger if not exists items_ai after insert on items begin
		insert into search(rowid, title, content) values (new.id, new.title, strip_html(new.content));
	end`,
	`create trigger if not exists items_ad after delete on items begin
		insert into search(search, rowid, title, content) values('delete', old.id, old.title, strip_html(old.content));
	end`,
	`create trigger if not exists items_au after update of title, content on items begin
		insert into search(search, rowid, title, content) values('delete', old.id, old.title, strip_html(old.content));
		insert into search(rowid, title, content) values (new.id, new.title, strip_html(new.content));
	end`,
}

func ensureSchema(db *sql.DB) error {
	for _, stmt := range schemaStatements {
		if _, err := db.Exec(stmt); err != nil {
			log.Printf("sqlite schema: %v", err)
			return err
		}
	}
	return nil
}
