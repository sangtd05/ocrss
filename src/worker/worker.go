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

type feedTask struct {
	store storage.Storage
	feed  model.Feed
}

type feedResult struct {
	store storage.Storage
	items []model.Item
}

type Worker struct {
	db         storage.Storage
	multi      *storage.Multi
	client     *http.Client
	pending    atomic.Int32
	refreshMin atomic.Int64
	refresh    *time.Ticker
	reflock    sync.Mutex
	stopper    chan bool
	multiOnce  sync.Once
}

func NewWorker(db storage.Storage, client *http.Client) *Worker {
	return &Worker{db: db, client: client}
}

func NewMultiWorker(multi *storage.Multi, client *http.Client) *Worker {
	return &Worker{multi: multi, client: client}
}

func (w *Worker) FeedsPending() int32 {
	return w.pending.Load()
}

func (w *Worker) stores() []storage.Storage {
	if w.multi == nil {
		if w.db == nil {
			return nil
		}
		return []storage.Storage{w.db}
	}
	keys, err := w.multi.Users()
	if err != nil {
		log.Print(err)
		return nil
	}
	stores := make([]storage.Storage, 0, len(keys))
	for _, key := range keys {
		store, err := w.multi.ForUser(key)
		if err != nil {
			log.Print(err)
			continue
		}
		stores = append(stores, store)
	}
	return stores
}

func (w *Worker) StartFeedCleaner() {
	w.cleanOldItems()
	ticker := time.NewTicker(time.Hour * 24)
	go func() {
		for range ticker.C {
			w.cleanOldItems()
		}
	}()
}

func (w *Worker) cleanOldItems() {
	for _, store := range w.stores() {
		store.DeleteOldItems()
	}
}

func (w *Worker) FindFeedFavicon(store storage.Storage, feed model.Feed) {
	icon, err := findFavicon(w.client, feed.Link, feed.FeedLink)
	if err != nil {
		log.Printf("Failed to find favicon for %s (%s): %s", feed.FeedLink, feed.Link, err)
	}
	if icon != nil {
		store.UpdateFeed(feed.Id, model.UpdateFeedParams{Icon: model.SetNullable(icon)})
	}
}

func (w *Worker) SetRefreshRate(minute int64) {
	if w.multi != nil {
		w.multiOnce.Do(func() {
			w.stopper = make(chan bool)
			w.refresh = time.NewTicker(time.Minute)
			go func(fire <-chan time.Time, stop <-chan bool) {
				log.Print("auto-refresh multi-user scheduler: checking every 1m")
				for {
					select {
					case <-fire:
						w.RefreshDueFeeds()
					case <-stop:
						return
					}
				}
			}(w.refresh.C, w.stopper)
		})
		return
	}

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

func (w *Worker) RefreshFeed(store storage.Storage, feedID int64) {
	if store == nil {
		store = w.db
	}
	if store == nil {
		return
	}
	feed := store.GetFeed(feedID)
	if feed == nil {
		log.Printf("Feed %d not found", feedID)
		return
	}
	log.Printf("Refreshing feed %s", feed.Title)
	tasks := []feedTask{{store: store, feed: *feed}}
	w.pending.Add(int32(len(tasks)))
	go w.refreshTasks(tasks)
}

func (w *Worker) RefreshDueFeeds() {
	if w.multi != nil {
		w.refreshDueMulti()
		return
	}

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
	due := w.dueFeedsFor(w.db, now, minMinutes)
	if len(due) == 0 {
		return
	}

	log.Printf("Refreshing %d due feeds", len(due))
	tasks := make([]feedTask, len(due))
	for i, feed := range due {
		tasks[i] = feedTask{store: w.db, feed: feed}
	}
	w.pending.Store(int32(len(tasks)))
	go w.refreshTasks(tasks)
}

func (w *Worker) refreshDueMulti() {
	w.reflock.Lock()
	defer w.reflock.Unlock()

	if w.pending.Load() > 0 {
		log.Print("Refreshing already in progress")
		return
	}

	now := time.Now().UTC()
	var tasks []feedTask
	for _, store := range w.stores() {
		minMinutes := store.GetSettings().RefreshRate
		if minMinutes <= 0 {
			continue
		}
		for _, feed := range w.dueFeedsFor(store, now, minMinutes) {
			tasks = append(tasks, feedTask{store: store, feed: feed})
		}
	}
	if len(tasks) == 0 {
		return
	}
	log.Printf("Refreshing %d due feeds", len(tasks))
	w.pending.Store(int32(len(tasks)))
	go w.refreshTasks(tasks)
}

func (w *Worker) dueFeedsFor(store storage.Storage, now time.Time, minMinutes int64) []model.Feed {
	feeds := store.ListFeeds()
	if len(feeds) == 0 {
		return nil
	}
	states, err := store.ListFeedStates()
	if err != nil {
		log.Print(err)
	}
	lastRefreshed := make(map[int64]time.Time, len(states))
	for _, state := range states {
		lastRefreshed[state.FeedID] = state.LastRefreshed
	}
	counts := store.WeeklyItemCounts(now.Add(-schedule.Week))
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

	var tasks []feedTask
	for _, store := range w.stores() {
		for _, feed := range store.ListFeeds() {
			tasks = append(tasks, feedTask{store: store, feed: feed})
		}
	}
	if len(tasks) == 0 {
		log.Print("Nothing to refresh")
		return
	}

	log.Print("Refreshing feeds")
	w.pending.Store(int32(len(tasks)))
	go w.refreshTasks(tasks)
}

func (w *Worker) refreshStoreFeeds(store storage.Storage) {
	w.reflock.Lock()
	if w.pending.Load() > 0 {
		w.reflock.Unlock()
		log.Print("Refreshing already in progress")
		return
	}
	feeds := store.ListFeeds()
	if len(feeds) == 0 {
		w.reflock.Unlock()
		return
	}
	tasks := make([]feedTask, len(feeds))
	for i, feed := range feeds {
		tasks[i] = feedTask{store: store, feed: feed}
	}
	w.pending.Store(int32(len(tasks)))
	w.reflock.Unlock()
	go w.refreshTasks(tasks)
}

func (w *Worker) refreshTasks(tasks []feedTask) {
	srcqueue := make(chan feedTask, len(tasks))
	dstqueue := make(chan feedResult)

	for range NUM_WORKERS {
		go w.worker(srcqueue, dstqueue)
	}

	for _, task := range tasks {
		srcqueue <- task
	}
	for range tasks {
		result := <-dstqueue
		if len(result.items) > 0 {
			result.store.CreateItems(result.items)
		}
		w.pending.Add(-1)
	}
	close(srcqueue)
	close(dstqueue)

	log.Printf("Finished refreshing %d feeds", len(tasks))
}

func (w *Worker) worker(srcqueue <-chan feedTask, dstqueue chan<- feedResult) {
	for task := range srcqueue {
		feed := task.feed
		store := task.store
		empty := ""
		store.UpdateFeedState(feed.Id, model.UpdateFeedStateParams{LastError: &empty})

		items, err := listItemsWithStore(store, w.client, feed)
		if err != nil {
			errMsg := err.Error()
			store.UpdateFeedState(feed.Id, model.UpdateFeedStateParams{LastError: &errMsg})
		}
		refreshedAt := time.Now().UTC()
		store.UpdateFeedState(feed.Id, model.UpdateFeedStateParams{LastRefreshed: &refreshedAt})
		if len(items) > 0 && feed.Icon == nil {
			w.FindFeedFavicon(store, feed)
		}
		dstqueue <- feedResult{store: store, items: items}
	}
}

func (w *Worker) dueFeeds(now time.Time, minMinutes int64) []model.Feed {
	return w.dueFeedsFor(w.db, now, minMinutes)
}
