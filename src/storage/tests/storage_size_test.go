package tests

import (
	"testing"
	"time"

	"github.com/sangtd05/ocrss/src/storage"
	"github.com/sangtd05/ocrss/src/storage/model"
)

func TestStorageSize(t *testing.T) {
	dbtest(t, func(t *testing.T, db storage.Storage) {
		feed := db.CreateFeed(model.CreateFeedParams{
			Title:    "feed",
			FeedLink: "https://example.com/size.xml",
		})
		if feed == nil {
			t.Fatal("CreateFeed failed")
		}
		date := time.Date(2025, 2, 3, 4, 5, 6, 0, time.UTC)
		if !db.CreateItems([]model.Item{
			{
				GUID:       "s1",
				FeedId:     feed.Id,
				Title:      "one",
				Content:    "<p>first content</p>",
				Date:       date,
				MediaLinks: model.MediaLinks{{URL: "https://example.com/a.jpg", Type: "image"}},
			},
			{
				GUID:    "s2",
				FeedId:  feed.Id,
				Title:   "two",
				Content: "<p>second content</p>",
				Date:    date.Add(time.Hour),
			},
		}) {
			t.Fatal("CreateItems failed")
		}

		icon := model.Icon([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x01, 0x02, 0x03})
		if ok, err := db.UpdateFeed(feed.Id, model.UpdateFeedParams{Icon: model.SetNullable(&icon)}); !ok || err != nil {
			t.Fatalf("UpdateFeed icon: ok=%v err=%v", ok, err)
		}

		stat := db.StorageSize()
		if stat.Items != 2 {
			t.Fatalf("items = %d, want 2", stat.Items)
		}
		if minBytes := int64(20 + len(icon)); stat.Bytes < minBytes {
			t.Fatalf("bytes = %d, want at least %d", stat.Bytes, minBytes)
		}
	})
}
