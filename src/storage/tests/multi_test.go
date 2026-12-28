package tests

import (
	"sort"
	"testing"
	"time"

	"github.com/sangtd05/ocrss/src/storage"
	"github.com/sangtd05/ocrss/src/storage/model"
)

func TestMultiUserIsolation(t *testing.T) {
	multitest(t, func(t *testing.T, url string) {
		multi, err := storage.NewMulti(url)
		if err != nil {
			t.Fatalf("NewMulti: %v", err)
		}

		alice, err := multi.ForUser("alice")
		if err != nil {
			t.Fatalf("ForUser alice: %v", err)
		}
		aliceAgain, err := multi.ForUser(" alice ")
		if err != nil {
			t.Fatalf("ForUser alice trimmed: %v", err)
		}
		if alice != aliceAgain {
			t.Fatal("expected cached store for the same user key")
		}

		bob, err := multi.ForUser("bob")
		if err != nil {
			t.Fatalf("ForUser bob: %v", err)
		}

		if _, err := multi.ForUser("   "); err == nil {
			t.Fatal("expected error for empty user key")
		}

		folderAlice := alice.CreateFolder("Inbox")
		folderBob := bob.CreateFolder("Inbox")
		if folderAlice == nil || folderBob == nil {
			t.Fatalf("folder creation failed: alice=%v bob=%v", folderAlice, folderBob)
		}

		feedAlice := alice.CreateFeed(model.CreateFeedParams{
			Title:    "Alice feed",
			FeedLink: "https://example.com/shared.xml",
			FolderID: &folderAlice.Id,
		})
		feedBob := bob.CreateFeed(model.CreateFeedParams{
			Title:    "Bob feed",
			FeedLink: "https://example.com/shared.xml",
			FolderID: &folderBob.Id,
		})
		if feedAlice == nil || feedBob == nil {
			t.Fatalf("feed creation failed: alice=%v bob=%v", feedAlice, feedBob)
		}

		now := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
		if !alice.CreateItems([]model.Item{{
			GUID:    "g1",
			FeedId:  feedAlice.Id,
			Title:   "Alice item",
			Content: "<p>hello alice</p>",
			Date:    now,
		}}) {
			t.Fatal("CreateItems failed")
		}

		if got := alice.CountItems(); got != 1 {
			t.Fatalf("alice items = %d, want 1", got)
		}
		if got := bob.CountItems(); got != 0 {
			t.Fatalf("bob items = %d, want 0", got)
		}
		if got := len(alice.ListFeeds()); got != 1 {
			t.Fatalf("alice feeds = %d, want 1", got)
		}
		if got := len(bob.ListFeeds()); got != 1 {
			t.Fatalf("bob feeds = %d, want 1", got)
		}
		if got := bob.ListFeeds()[0].Title; got != "Bob feed" {
			t.Fatalf("bob feed title = %q, want Bob feed", got)
		}
		if got := alice.ListItems(model.ItemFilter{}, 10, true, true); len(got) != 1 || got[0].Title != "Alice item" {
			t.Fatalf("alice list items = %v", got)
		}

		theme := "sepia"
		if !alice.UpdateSettings(model.UpdateSettingsParams{ThemeName: &theme}) {
			t.Fatal("alice UpdateSettings failed")
		}
		if got := bob.GetSettings().ThemeName; got == "sepia" {
			t.Fatal("bob settings leaked from alice")
		}
		if got := alice.GetSettings().ThemeName; got != "sepia" {
			t.Fatalf("alice theme = %q, want sepia", got)
		}

		if stat := alice.StorageSize(); stat.Items != 1 || stat.Bytes <= 0 {
			t.Fatalf("alice storage stat = %+v", stat)
		}
		if stat := bob.StorageSize(); stat.Items != 0 {
			t.Fatalf("bob storage stat = %+v", stat)
		}

		users, err := multi.Users()
		if err != nil {
			t.Fatalf("Users: %v", err)
		}
		sort.Strings(users)
		if len(users) != 2 || users[0] != "alice" || users[1] != "bob" {
			t.Fatalf("Users = %v, want [alice bob]", users)
		}

		if err := multi.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}

		reopened, err := storage.NewMulti(url)
		if err != nil {
			t.Fatalf("NewMulti reopen: %v", err)
		}
		defer reopened.Close()

		users, err = reopened.Users()
		if err != nil {
			t.Fatalf("Users after reopen: %v", err)
		}
		sort.Strings(users)
		if len(users) != 2 || users[0] != "alice" || users[1] != "bob" {
			t.Fatalf("Users after reopen = %v, want [alice bob]", users)
		}

		aliceReopened, err := reopened.ForUser("alice")
		if err != nil {
			t.Fatalf("ForUser alice after reopen: %v", err)
		}
		if got := aliceReopened.CountItems(); got != 1 {
			t.Fatalf("alice items after reopen = %d, want 1", got)
		}
		if got := len(aliceReopened.ListFolders()); got != 1 || aliceReopened.ListFolders()[0].Title != "Inbox" {
			t.Fatalf("alice folders after reopen = %v", aliceReopened.ListFolders())
		}
		if got := aliceReopened.GetSettings().ThemeName; got != "sepia" {
			t.Fatalf("alice theme after reopen = %q, want sepia", got)
		}

		bobReopened, err := reopened.ForUser("bob")
		if err != nil {
			t.Fatalf("ForUser bob after reopen: %v", err)
		}
		if got := bobReopened.CountItems(); got != 0 {
			t.Fatalf("bob items after reopen = %d, want 0", got)
		}
	})
}
