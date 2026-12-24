package mysql

import (
	"cmp"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sangtd05/ocrss/src/content/htmlutil"
	"github.com/sangtd05/ocrss/src/storage/model"
)

type MediaLinks model.MediaLinks

func (m *MediaLinks) Scan(src any) error {
	switch data := src.(type) {
	case []byte:
		return json.Unmarshal(data, m)
	case string:
		return json.Unmarshal([]byte(data), m)
	default:
		return nil
	}
}

func (m MediaLinks) Value() (driver.Value, error) {
	return json.Marshal(m)
}

func mysqlTime(t time.Time) time.Time {
	if t.IsZero() || t.Year() < 1000 || t.Year() > 9999 {
		return time.Unix(0, 0).UTC()
	}
	return t
}

func truncateSearchText(s string) string {
	const maxLen = 60000
	if len(s) <= maxLen {
		return s
	}
	b := s[:maxLen]
	for len(b) > 0 && !utf8.ValidString(b) {
		b = b[:len(b)-1]
	}
	return b
}

func (s *MySQLStorage) CreateItems(items []model.Item) bool {
	tx, err := s.db.Begin()
	if err != nil {
		log.Print(err)
		return false
	}

	now := time.Now().UTC()

	slices.SortStableFunc(items, func(a, b model.Item) int {
		sa := a.Date.Format(time.RFC3339) + "::" + a.GUID
		sb := b.Date.Format(time.RFC3339) + "::" + b.GUID
		return cmp.Compare(sa, sb)
	})

	for _, item := range items {
		searchText := truncateSearchText(item.Title + " " + htmlutil.ExtractText(item.Content))
		_, err = tx.Exec(`
			insert into items (
				guid, feed_id, title, link, date,
				content, media_links,
				date_arrived, last_arrived, status,
				search
			)
			values (
				?, ?, ?, ?, ?,
				?, ?,
				?, ?, ?,
				?
			)
			on duplicate key update
				last_arrived = VALUES(last_arrived)`,
			item.GUID,
			item.FeedId,
			item.Title,
			item.Link,
			mysqlTime(item.Date),
			item.Content,
			MediaLinks(item.MediaLinks),
			now,
			now,
			item.Status,
			searchText,
		)
		if err != nil {
			log.Print(err)
			if err = tx.Rollback(); err != nil {
				log.Print(err)
				return false
			}
			return false
		}
	}
	if err = tx.Commit(); err != nil {
		log.Print(err)
		return false
	}
	return true
}

func escapeLike(term string) string {
	r := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")
	return "%" + r.Replace(term) + "%"
}

func listQueryPredicate(filter model.ItemFilter, newestFirst bool) (string, []any) {
	cond := make([]string, 0)
	args := make([]any, 0)

	if filter.FolderID != nil {
		cond = append(cond, "i.feed_id in (select id from feeds where folder_id = ?)")
		args = append(args, *filter.FolderID)
	}
	if filter.FeedID != nil {
		cond = append(cond, "i.feed_id = ?")
		args = append(args, *filter.FeedID)
	}
	if filter.Status != nil {
		cond = append(cond, "i.status = ?")
		args = append(args, *filter.Status)
	}
	if filter.Search != nil {
		words := strings.Fields(*filter.Search)
		if len(words) == 0 {
			cond = append(cond, "1 = 0")
		} else {
			terms := make([]string, len(words))
			for idx, word := range words {
				terms[idx] = "i.search like ? escape '!'"
				args = append(args, escapeLike(word))
			}
			cond = append(cond, "("+strings.Join(terms, " and ")+")")
		}
	}
	if filter.After != nil {
		compare := ">"
		if newestFirst {
			compare = "<"
		}
		cond = append(cond, fmt.Sprintf(
			"(i.date, i.id) %s (select date, id from items where id = ?)",
			compare,
		))
		args = append(args, *filter.After)
	}
	if filter.IDs != nil && len(*filter.IDs) > 0 {
		placeholders := make([]string, len(*filter.IDs))
		for i, id := range *filter.IDs {
			placeholders[i] = "?"
			args = append(args, id)
		}
		cond = append(cond, "i.id in ("+strings.Join(placeholders, ",")+")")
	}
	if filter.SinceID != nil {
		cond = append(cond, "i.id > ?")
		args = append(args, *filter.SinceID)
	}
	if filter.MaxID != nil {
		cond = append(cond, "i.id < ?")
		args = append(args, *filter.MaxID)
	}
	if filter.Before != nil {
		cond = append(cond, "i.date < ?")
		args = append(args, *filter.Before)
	}

	predicate := "true"
	if len(cond) > 0 {
		predicate = strings.Join(cond, " and ")
	}

	return predicate, args
}

func (s *MySQLStorage) CountItems() int {
	var count int
	err := s.db.QueryRow(`select count(*) from items`).Scan(&count)
	if err != nil {
		log.Print(err)
		return 0
	}
	return count
}

func (s *MySQLStorage) ListItems(
	filter model.ItemFilter,
	limit int,
	newestFirst bool,
	withContent bool,
) []model.Item {
	predicate, args := listQueryPredicate(filter, newestFirst)
	result := make([]model.Item, 0)

	order := "date desc, id desc"
	if !newestFirst {
		order = "date asc, id asc"
	}
	if filter.IDs != nil || filter.SinceID != nil {
		order = "i.id asc"
	}
	if filter.MaxID != nil {
		order = "i.id desc"
	}

	selectCols := "i.id, i.guid, i.feed_id, i.title, i.link, i.date, i.status, i.media_links"
	if withContent {
		selectCols += ", i.content"
	} else {
		selectCols += ", '' as content"
	}
	query := fmt.Sprintf(`
		select %s
		from items i
		where %s
		order by %s
		limit %d
		`, selectCols, predicate, order, limit)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		log.Print(err)
		return result
	}
	defer rows.Close()

	for rows.Next() {
		var x model.Item
		err = rows.Scan(
			&x.Id, &x.GUID, &x.FeedId,
			&x.Title, &x.Link, &x.Date,
			&x.Status, (*MediaLinks)(&x.MediaLinks), &x.Content,
		)
		if err != nil {
			log.Print(err)
			return result
		}
		result = append(result, x)
	}
	return result
}

func (s *MySQLStorage) GetItem(id int64) *model.Item {
	i := &model.Item{}
	err := s.db.QueryRow(`
		select
			i.id, i.guid, i.feed_id, i.title, i.link, i.content,
			i.date, i.status, i.media_links
		from items i
		where i.id = ?
	`, id).Scan(
		&i.Id, &i.GUID, &i.FeedId, &i.Title, &i.Link, &i.Content,
		&i.Date, &i.Status, (*MediaLinks)(&i.MediaLinks),
	)
	if err != nil {
		log.Print(err)
		return nil
	}
	return i
}

func (s *MySQLStorage) UpdateItem(id int64, params model.UpdateItemParams) bool {
	if params.Status == nil {
		return true
	}
	_, err := s.db.Exec(`update items set status = ? where id = ?`, *params.Status, id)
	return err == nil
}

func (s *MySQLStorage) MarkItemsRead(filter model.MarkFilter) bool {
	predicate, args := listQueryPredicate(model.ItemFilter{
		FolderID: filter.FolderID,
		FeedID:   filter.FeedID,
		Before:   filter.Before,
	}, false)
	query := fmt.Sprintf(`
		update items i set status = ?
		where %s and i.status != ?
		`, predicate)
	allArgs := append([]any{model.READ}, args...)
	allArgs = append(allArgs, model.STARRED)
	_, err := s.db.Exec(query, allArgs...)
	if err != nil {
		log.Print(err)
	}
	return err == nil
}

func (s *MySQLStorage) FeedStats() []model.FeedStat {
	result := make([]model.FeedStat, 0)
	rows, err := s.db.Query(`
		select
			feed_id,
			cast(sum(case status when ? then 1 else 0 end) as signed),
			cast(sum(case status when ? then 1 else 0 end) as signed)
		from items
		group by feed_id
	`, model.UNREAD, model.STARRED)
	if err != nil {
		log.Print(err)
		return result
	}
	defer rows.Close()

	for rows.Next() {
		stat := model.FeedStat{}
		rows.Scan(&stat.FeedId, &stat.UnreadCount, &stat.StarredCount)
		result = append(result, stat)
	}
	return result
}

func (s *MySQLStorage) DeleteOldItems() {
	settings := s.GetSettings()
	keepSize := max(settings.ItemsKeepSize, 1)
	keepDays := max(settings.ItemsKeepDays, 1)
	result, err := s.db.Exec(fmt.Sprintf(`
		delete i from items i
		join (
			select id
			from (
				select
					id,
					row_number() over (partition by feed_id order by date desc) as rn,
					last_arrived,
					max(last_arrived) over (partition by feed_id) as max_la
				from items
				where status != ?
			) ranked
			where rn > ?
			  and last_arrived < date_sub(max_la, interval %d day)
		) doomed on doomed.id = i.id
	`, keepDays), model.STARRED, keepSize)
	if err != nil {
		log.Print(err)
		return
	}
	numDeleted, err := result.RowsAffected()
	if err == nil && numDeleted > 0 {
		log.Printf("Deleted %d old items", numDeleted)
	}
}

func (s *MySQLStorage) WeeklyItemCounts(since time.Time) map[int64]int {
	result := make(map[int64]int)
	rows, err := s.db.Query(`select feed_id, count(*) from items where date >= ? group by feed_id`, since.UTC())
	if err != nil {
		log.Print(err)
		return result
	}
	defer rows.Close()
	for rows.Next() {
		var feedID int64
		var count int
		if err := rows.Scan(&feedID, &count); err != nil {
			log.Print(err)
			return result
		}
		result[feedID] = count
	}
	return result
}
