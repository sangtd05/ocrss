package worker

import (
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sangtd05/ocrss/src/schedule"
	"github.com/sangtd05/ocrss/src/storage"
	"github.com/sangtd05/ocrss/src/storage/model"
)

const NUM_WORKERS = 4

type Worker struct {
	db         storage.Storage
	client     *http.Client
	pending    atomic.Int32
	refreshMin atomic.Int64
	refresh    *time.Ticker
	reflock    sync.Mutex
	stopper    chan bool
}

func NewWorker(db storage.Storage, client *http.Client) *Worker {
	return &Worker{db: db, client: client}
}

func (w *Worker) FeedsPending() int32 {
	return w.pending.Load()
}

func (w *Worker) StartFeedCleaner() {
	go w.db.DeleteOldItems()
	ticker := time.NewTicker(time.Hour * 24)
	go func() {
		for {
			<-ticker.C
			w.db.DeleteOldItems()
		}
	}()
}

func (w *Worker) FindFeedFavicon(feed model.Feed) {
	icon, err := findFavicon(w.client, feed.Link, feed.FeedLink)
	if err != nil {
		log.Printf("Failed to find favicon for %s (%s): %s", feed.FeedLink, feed.Link, err)
	}
	if icon != nil {
		w.db.UpdateFeed(feed.Id, model.UpdateFeedParams{Icon: model.SetNullable(icon)})
	}
}

func (w *Worker) SetRefreshRate(minute int64) {
	if w.stopper != nil {
		w.refresh.Stop()
		w.refresh = nil
		w.stopper <- true
		w.stopper = nil
	}

	w.refreshMin.Store(minute)
	if minute == 0 {
		return
	}

	w.stopper = make(chan bool)
	w.refresh = time.NewTicker(time.Minute * time.Duration(minute))

	go func(fire <-chan time.Time, stop <-chan bool, m int64) {
		log.Printf("auto-refresh min %dm max 24h (check every %dm): starting", m, m)
		for {
			select {
			case <-fire:
				w.RefreshDueFeeds()
			case <-stop:
				log.Printf("auto-refresh min %dm: stopping", m)
				return
			}
		}
	}(w.refresh.C, w.stopper, minute)
}

func (w *Worker) RefreshFeed(feedID int64) {
	feed := w.db.GetFeed(feedID)
	if feed == nil {
		log.Printf("Feed %d not found", feedID)
		return
	}
	log.Printf("Refreshing feed %s", feed.Title)
	w.pending.Add(1)
	go w.refresher([]model.Feed{*feed})
}

func (w *Worker) RefreshDueFeeds() {
	minMinutes := w.refreshMin.Load()
	if minMinutes <= 0 {
		return
	}

	w.reflock.Lock()
	defer w.reflock.Unlock()

	if w.pending.Load() > 0 {
		log.Print("Refreshing already in progress")
		return
	}

	now := time.Now().UTC()
	due := w.dueFeeds(now, minMinutes)
	if len(due) == 0 {
		return
	}

	log.Printf("Refreshing %d due feeds", len(due))
	w.pending.Store(int32(len(due)))
	go w.refresher(due)
}

func (w *Worker) dueFeeds(now time.Time, minMinutes int64) []model.Feed {
	feeds := w.db.ListFeeds()
	if len(feeds) == 0 {
		return nil
	}
	states, err := w.db.ListFeedStates()
	if err != nil {
		log.Print(err)
	}
	lastRefreshed := make(map[int64]time.Time, len(states))
	for _, state := range states {
		lastRefreshed[state.FeedID] = state.LastRefreshed
	}
	counts := w.db.WeeklyItemCounts(now.Add(-schedule.Week))
	minInterval := time.Duration(minMinutes) * time.Minute

	due := make([]model.Feed, 0, len(feeds))
	for _, feed := range feeds {
		interval := schedule.Interval(counts[feed.Id], minInterval)
		last := lastRefreshed[feed.Id]
		if last.IsZero() || last.Year() < 2000 || !now.Before(last.Add(interval)) {
			due = append(due, feed)
		}
	}
	return due
}

func (w *Worker) RefreshFeeds() {
	w.reflock.Lock()
	defer w.reflock.Unlock()

	if w.pending.Load() > 0 {
		log.Print("Refreshing already in progress")
		return
	}

	feeds := w.db.ListFeeds()
	if len(feeds) == 0 {
		log.Print("Nothing to refresh")
		return
	}

	log.Print("Refreshing feeds")
	w.pending.Store(int32(len(feeds)))
	go w.refresher(feeds)
}

func (w *Worker) refresher(feeds []model.Feed) {
	// w.db.ResetFeedErrors()

	srcqueue := make(chan model.Feed, len(feeds))
	dstqueue := make(chan []model.Item)

	for range NUM_WORKERS {
		go w.worker(srcqueue, dstqueue)
	}

	for _, feed := range feeds {
		srcqueue <- feed
	}
	for range feeds {
		items := <-dstqueue
		if len(items) > 0 {
			w.db.CreateItems(items)
		}
		w.pending.Add(-1)
	}
	close(srcqueue)
	close(dstqueue)

	log.Printf("Finished refreshing %d feeds", len(feeds))
}

func (w *Worker) worker(srcqueue <-chan model.Feed, dstqueue chan<- []model.Item) {
	for feed := range srcqueue {
		empty := ""
		w.db.UpdateFeedState(feed.Id, model.UpdateFeedStateParams{LastError: &empty})

		items, err := listItems(w.client, feed)
		if err != nil {
			errMsg := err.Error()
			w.db.UpdateFeedState(feed.Id, model.UpdateFeedStateParams{LastError: &errMsg})
		}
		refreshedAt := time.Now().UTC()
		w.db.UpdateFeedState(feed.Id, model.UpdateFeedStateParams{LastRefreshed: &refreshedAt})
		if len(items) > 0 && feed.Icon == nil {
			w.FindFeedFavicon(feed)
		}
		dstqueue <- items
	}
}
