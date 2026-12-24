package tests

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sangtd05/ocrss/src/storage"
	"github.com/sangtd05/ocrss/src/storage/model"
)

func TestCreateFeed(t *testing.T) {
	dbtest(t, func(t *testing.T, db storage.Storage) {
		feed1 := db.CreateFeed(model.CreateFeedParams{Title: "title", Link: "http://example.com", FeedLink: "http://example.com/feed.xml"})
		if feed1 == nil || feed1.Id == 0 {
			t.Fatal("expected feed")
		}
		feed2 := db.GetFeed(feed1.Id)
		if feed2 == nil || !reflect.DeepEqual(feed1, feed2) {
			t.Fatal("invalid feed")
		}
	})
}

func TestCreateFeedSameLink(t *testing.T) {
	dbtest(t, func(t *testing.T, db storage.Storage) {
		feed1 := db.CreateFeed(model.CreateFeedParams{Title: "title", FeedLink: "http://example1.com/feed.xml"})
		if feed1 == nil || feed1.Id == 0 {
			t.Fatal("expected feed")
		}

		for range 10 {
			db.CreateFeed(model.CreateFeedParams{Title: "title", FeedLink: "http://example2.com/feed.xml"})
		}

		feed2 := db.CreateFeed(model.CreateFeedParams{Title: "title", Link: "http://example.com", FeedLink: "http://example1.com/feed.xml"})
		if feed1.Id != feed2.Id {
			t.Fatalf("expected the same feed.\nwant: %#v\nhave: %#v", feed1, feed2)
		}
	})
}

func TestReadFeed(t *testing.T) {
	dbtest(t, func(t *testing.T, db storage.Storage) {
		if db.GetFeed(100500) != nil {
			t.Fatal("cannot get nonexistent feed")
		}

		feed1 := db.CreateFeed(model.CreateFeedParams{Title: "feed 1", Link: "http://example1.com", FeedLink: "http://example1.com/feed.xml"})
		feed2 := db.CreateFeed(model.CreateFeedParams{Title: "feed 2", Link: "http://example2.com", FeedLink: "http://example2.com/feed.xml"})
		feeds := db.ListFeeds()
		if !reflect.DeepEqual(feeds, []model.Feed{*feed1, *feed2}) {
			t.Fatalf("invalid feed list: %#v", feeds)
		}
	})
}

func TestUpdateFeed(t *testing.T) {
	dbtest(t, func(t *testing.T, db storage.Storage) {
		feed1 := db.CreateFeed(model.CreateFeedParams{Title: "feed 1", Link: "http://example1.com", FeedLink: "http://example1.com/feed.xml"})
		folder := db.CreateFolder("test")
		icon := model.Icon("icon")

		title := "newtitle"
		db.UpdateFeed(feed1.Id, model.UpdateFeedParams{
			Title:    &title,
			FolderID: model.SetNullable(&folder.Id),
			Icon:     model.SetNullable(&icon),
		})

		feed2 := db.GetFeed(feed1.Id)
		if feed2.Title != "newtitle" {
			t.Error("invalid title")
		}
		if feed2.FolderId == nil || *feed2.FolderId != folder.Id {
			t.Error("invalid folder")
		}
		if feed2.Icon == nil || string(*feed2.Icon) != "icon" {
			t.Error("invalid icon")
		}
	})
}

func TestFeedStats(t *testing.T) {
	dbtest(t, func(t *testing.T, db storage.Storage) {
		// empty
		stats := db.FeedStats()
		if len(stats) != 0 {
			t.Errorf("expected 0 stats, got %d", len(stats))
		}

		scope := testItemsSetup(db)

		stats = db.FeedStats()
		statByFeed := make(map[int64]model.FeedStat)
		for _, s := range stats {
			statByFeed[s.FeedId] = s
		}

		for _, tc := range []struct {
			feedID  int64
			unread  int64
			starred int64
		}{
			{scope.feed11.Id, 1, 1},
			{scope.feed12.Id, 1, 0},
			{scope.feed21.Id, 0, 1},
			{scope.feed01.Id, 1, 1},
		} {
			s, ok := statByFeed[tc.feedID]
			if !ok {
				t.Errorf("feed %d missing from stats", tc.feedID)
				continue
			}
			if s.UnreadCount != tc.unread {
				t.Errorf("feed %d unread: expected %d, got %d", tc.feedID, tc.unread, s.UnreadCount)
			}
			if s.StarredCount != tc.starred {
				t.Errorf("feed %d starred: expected %d, got %d", tc.feedID, tc.starred, s.StarredCount)
			}
		}

		// mark feed11 read, verify stats update
		db.MarkItemsRead(model.MarkFilter{FeedID: &scope.feed11.Id})
		stats = db.FeedStats()
		statByFeed = make(map[int64]model.FeedStat)
		for _, s := range stats {
			statByFeed[s.FeedId] = s
		}
		if s := statByFeed[scope.feed11.Id]; s.UnreadCount != 0 {
			t.Errorf("feed11 unread after mark-read: expected 0, got %d", s.UnreadCount)
		}
		if s := statByFeed[scope.feed11.Id]; s.StarredCount != 1 {
			t.Errorf("feed11 starred after mark-read: expected 1, got %d", s.StarredCount)
		}
	})
}

func TestDeleteFeed(t *testing.T) {
	dbtest(t, func(t *testing.T, db storage.Storage) {
		feed1 := db.CreateFeed(model.CreateFeedParams{Title: "title", Link: "http://example.com", FeedLink: "http://example.com/feed.xml"})

		if db.DeleteFeed(100500) {
			t.Error("cannot delete what does not exist")
		}

		if !db.DeleteFeed(feed1.Id) {
			t.Fatal("did not delete existing feed")
		}
		if db.GetFeed(feed1.Id) != nil {
			t.Fatal("feed still exists")
		}
	})
}

func TestFeedPositionOrder(t *testing.T) {
	dbtest(t, func(t *testing.T, db storage.Storage) {
		folder := db.CreateFolder("folder")
		f1 := db.CreateFeed(model.CreateFeedParams{Title: "b", FeedLink: "http://b.xml", FolderID: &folder.Id})
		f2 := db.CreateFeed(model.CreateFeedParams{Title: "a", FeedLink: "http://a.xml", FolderID: &folder.Id})
		root := db.CreateFeed(model.CreateFeedParams{Title: "root", FeedLink: "http://root.xml"})
		if f1.Position == f2.Position || root.Position != 2 {
			t.Fatalf("expected append positions, got %d,%d,%d", f1.Position, f2.Position, root.Position)
		}

		pos0, pos1 := 0, 1
		if _, err := db.UpdateFeed(f2.Id, model.UpdateFeedParams{Position: &pos0}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.UpdateFeed(f1.Id, model.UpdateFeedParams{Position: &pos1}); err != nil {
			t.Fatal(err)
		}
		feeds := db.ListFeeds()
		order := make([]string, 0, len(feeds))
		for _, f := range feeds {
			order = append(order, f.Title)
		}
		if !reflect.DeepEqual(order, []string{"a", "b", "root"}) {
			t.Fatalf("unexpected order: %v", order)
		}

		if _, err := db.UpdateFeed(f2.Id, model.UpdateFeedParams{FolderID: model.SetNullable[int64](nil), Position: &pos1}); err != nil {
			t.Fatal(err)
		}
		f := db.GetFeed(f2.Id)
		if f.FolderId != nil || f.Position != 1 {
			t.Fatalf("expected feed moved to root with position 1, got folder=%v position=%d", f.FolderId, f.Position)
		}
	})
}

func TestFeedIconPersistence(t *testing.T) {
	dbtest(t, func(t *testing.T, db storage.Storage) {
		feedID := db.CreateFeed(model.CreateFeedParams{Title: "icon", FeedLink: "http://icon.xml"}).Id
		f := db.GetFeed(feedID)
		iconBytes := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d}
		icon := model.Icon(iconBytes)
		if ok, err := db.UpdateFeed(f.Id, model.UpdateFeedParams{Icon: model.SetNullable(&icon)}); !ok || err != nil {
			t.Fatalf("UpdateFeed failed: %v", err)
		}
		got := db.GetFeed(f.Id)
		if got == nil || got.Icon == nil || !reflect.DeepEqual([]byte(*got.Icon), iconBytes) {
			t.Fatalf("GetFeed icon mismatch: %v", got)
		}
		if uri := got.Icon.DataURI(); !strings.HasPrefix(uri, "data:image/png;base64,") {
			t.Errorf("GetFeed unexpected data URI: %s", uri)
		}
		feeds := db.ListFeeds()
		if len(feeds) != 1 || feeds[0].Icon == nil || !reflect.DeepEqual([]byte(*feeds[0].Icon), iconBytes) {
			t.Fatalf("ListFeeds icon mismatch: %#v", feeds)
		}
		if uri := feeds[0].Icon.DataURI(); !strings.HasPrefix(uri, "data:image/png;base64,") {
			t.Errorf("ListFeeds unexpected data URI: %s", uri)
		}
		other := db.CreateFeed(model.CreateFeedParams{Title: "other", FeedLink: "http://other.xml"})
		otherIcon := model.Icon([]byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 0x4a, 0x46})
		if ok, err := db.UpdateFeed(other.Id, model.UpdateFeedParams{Icon: model.SetNullable(&otherIcon)}); !ok || err != nil {
			t.Fatalf("UpdateFeed other failed: %v", err)
		}
		for _, f := range db.ListFeeds() {
			if f.Id == feedID && (f.Icon == nil || !reflect.DeepEqual([]byte(*f.Icon), iconBytes)) {
				t.Fatalf("ListFeeds multi-row corrupted icon: %v", f.Icon)
			}
		}
		if ok, err := db.UpdateFeed(f.Id, model.UpdateFeedParams{Icon: model.SetNullable[model.Icon](nil)}); !ok || err != nil {
			t.Fatalf("clear icon failed: %v", err)
		}
		if got := db.GetFeed(f.Id); got == nil || got.Icon != nil {
			t.Errorf("expected nil icon after clear, got %#v", got)
		}
	})
}
