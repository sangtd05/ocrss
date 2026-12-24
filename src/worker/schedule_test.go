package worker

import (
	"testing"
	"time"

	"github.com/sangtd05/ocrss/src/storage"
	"github.com/sangtd05/ocrss/src/storage/model"
)

func TestDueFeeds(t *testing.T) {
	db, err := storage.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	w := NewWorker(db, nil)

	fast := db.CreateFeed(model.CreateFeedParams{Title: "fast", FeedLink: "http://fast"})
	slow := db.CreateFeed(model.CreateFeedParams{Title: "slow", FeedLink: "http://slow"})
	never := db.CreateFeed(model.CreateFeedParams{Title: "never", FeedLink: "http://never"})

	now := time.Now().UTC()
	items := []model.Item{}
	for i := range 28 {
		items = append(items, model.Item{GUID: string(rune('a' + i)), FeedId: fast.Id, Title: "fast", Date: now.Add(-time.Hour)})
	}
	items = append(items, model.Item{GUID: "slow-1", FeedId: slow.Id, Title: "slow", Date: now.Add(-2 * time.Hour)})
	db.CreateItems(items)

	refreshed := now.Add(-2 * time.Hour)
	db.UpdateFeedState(fast.Id, model.UpdateFeedStateParams{LastRefreshed: &refreshed})
	db.UpdateFeedState(slow.Id, model.UpdateFeedStateParams{LastRefreshed: &refreshed})

	due := w.dueFeeds(now, 30)
	if len(due) != 1 || due[0].Id != never.Id {
		t.Fatalf("expected only never feed due (fast interval 6h, slow 24h), got %+v", due)
	}

	old := now.Add(-7 * time.Hour)
	db.UpdateFeedState(fast.Id, model.UpdateFeedStateParams{LastRefreshed: &old})
	due = w.dueFeeds(now, 30)
	if len(due) != 2 {
		t.Fatalf("expected fast and never due, got %+v", due)
	}
}
