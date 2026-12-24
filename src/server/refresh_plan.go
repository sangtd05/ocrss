package server

import (
	"log"
	"net/http"
	"time"

	"github.com/sangtd05/ocrss/src/schedule"
)

type RefreshPlanFeed struct {
	FeedID          int64  `json:"feed_id"`
	Title           string `json:"title"`
	WeeklyItems     int    `json:"weekly_items"`
	IntervalSeconds int64  `json:"interval_seconds"`
	LastRefreshed   int64  `json:"last_refreshed"`
	NextRefresh     int64  `json:"next_refresh"`
}

func (s *Server) handleFeedRefreshPlan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	settings := s.db(r).GetSettings()
	minDuration := time.Duration(settings.RefreshRate) * time.Minute
	if minDuration <= 0 {
		minDuration = time.Minute
	}

	now := time.Now().UTC()
	counts := s.db(r).WeeklyItemCounts(now.Add(-schedule.Week))
	states, err := s.db(r).ListFeedStates()
	if err != nil {
		log.Print(err)
	}
	lastRefreshed := make(map[int64]time.Time, len(states))
	for _, state := range states {
		lastRefreshed[state.FeedID] = state.LastRefreshed
	}

	feeds := s.db(r).ListFeeds()
	plan := make([]RefreshPlanFeed, 0, len(feeds))
	for _, feed := range feeds {
		weekly := counts[feed.Id]
		interval := int64(schedule.Interval(weekly, minDuration) / time.Second)
		last := lastRefreshed[feed.Id]
		var lastUnix, nextUnix int64
		if !last.IsZero() && last.Year() >= 2000 {
			lastUnix = last.Unix()
			nextUnix = last.Add(time.Duration(interval) * time.Second).Unix()
		} else {
			nextUnix = now.Unix()
		}
		plan = append(plan, RefreshPlanFeed{
			FeedID:          feed.Id,
			Title:           feed.Title,
			WeeklyItems:     weekly,
			IntervalSeconds: interval,
			LastRefreshed:   lastUnix,
			NextRefresh:     nextUnix,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"refresh_rate": settings.RefreshRate,
		"auto_refresh": settings.RefreshRate > 0,
		"feeds":        plan,
	})
}
