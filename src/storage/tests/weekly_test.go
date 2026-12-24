package tests

import (
	"testing"
	"time"

	"github.com/sangtd05/ocrss/src/storage"
	"github.com/sangtd05/ocrss/src/storage/model"
)

func TestWeeklyItemCounts(t *testing.T) {
	dbtest(t, func(t *testing.T, db storage.Storage) {
		feed := db.CreateFeed(model.CreateFeedParams{Title: "f", FeedLink: "http://weekly.xml"})
		other := db.CreateFeed(model.CreateFeedParams{Title: "o", FeedLink: "http://weekly2.xml"})
		now := time.Now().UTC()
		db.CreateItems([]model.Item{
			{GUID: "a", FeedId: feed.Id, Title: "a", Date: now.Add(-48 * time.Hour)},
			{GUID: "b", FeedId: feed.Id, Title: "b", Date: now.Add(-1 * time.Hour)},
			{GUID: "c", FeedId: feed.Id, Title: "c", Date: now.Add(-10 * 24 * time.Hour)},
			{GUID: "d", FeedId: other.Id, Title: "d", Date: now.Add(-2 * time.Hour)},
		})
		counts := db.WeeklyItemCounts(now.Add(-7 * 24 * time.Hour))
		if counts[feed.Id] != 2 {
			t.Errorf("feed weekly count = %d, want 2", counts[feed.Id])
		}
		if counts[other.Id] != 1 {
			t.Errorf("other weekly count = %d, want 1", counts[other.Id])
		}
	})
}
