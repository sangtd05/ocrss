package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sangtd05/ocrss/src/storage"
	"github.com/sangtd05/ocrss/src/storage/model"
)

func testServer() *Server {
	db, _ := storage.New(":memory:")

	server := NewServer("127.0.0.1:8000")
	server.Storage = NewLocalStorage(db)

	return server
}

type fakeIngestor struct {
	result AddFeedResult
	err    error
}

func (f fakeIngestor) AddFeed(ctx context.Context, store storage.Storage, feed FeedLink) (AddFeedResult, error) {
	return f.result, f.err
}

func (f fakeIngestor) AddOPML(ctx context.Context, store storage.Storage, file io.Reader) error {
	return f.err
}

func newFeedCreateServer(t *testing.T, ingestor FeedIngestor) http.Handler {
	t.Helper()
	db, err := storage.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer("127.0.0.1:8000")
	server.Storage = NewLocalStorage(db)
	server.Ingestor = ingestor
	return server.Handler()
}

func feedCreateRequest(t *testing.T, handler http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("POST", "/api/feeds", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestFeedCreateSuccess(t *testing.T) {
	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)

	feed := &model.Feed{Id: 1, Title: "RSS Title", FeedLink: "http://example.com/feed"}

	handler := newFeedCreateServer(t, fakeIngestor{result: AddFeedResult{Feed: feed}})
	recorder := feedCreateRequest(t, handler, `{"url":"http://example.com"}`)

	if recorder.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Result().StatusCode)
	}
	var resp map[string]any
	json.NewDecoder(recorder.Result().Body).Decode(&resp)
	if resp["status"] != "success" {
		t.Fatalf("expected success, got %v", resp["status"])
	}
}

func TestFeedCreateMultiple(t *testing.T) {
	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)

	choices := []FeedLink{{URL: "http://example.com/rss", Title: "RSS"}}
	handler := newFeedCreateServer(t, fakeIngestor{result: AddFeedResult{Choices: choices}})
	recorder := feedCreateRequest(t, handler, `{"url":"http://example.com"}`)

	if recorder.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Result().StatusCode)
	}
	var resp map[string]any
	json.NewDecoder(recorder.Result().Body).Decode(&resp)
	if resp["status"] != "multiple" {
		t.Fatalf("expected multiple, got %v", resp["status"])
	}
	if len(resp["choice"].([]any)) != 1 {
		t.Fatalf("expected 1 choice, got %v", resp["choice"])
	}
}

func TestFeedCreateError(t *testing.T) {
	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)

	handler := newFeedCreateServer(t, fakeIngestor{err: errors.New("discovery failed")})
	recorder := feedCreateRequest(t, handler, `{"url":"http://example.com"}`)

	if recorder.Result().StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", recorder.Result().StatusCode)
	}
}

type crawlTestTransport struct {
	target *url.URL
}

func (t *crawlTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme = t.target.Scheme
	req.URL.Host = t.target.Host
	return http.DefaultTransport.RoundTrip(req)
}

func newCrawlTestServer(t *testing.T, handler http.HandlerFunc) *Server {
	t.Helper()

	target := httptest.NewServer(handler)
	t.Cleanup(target.Close)

	targetURL, err := url.Parse(target.URL)
	if err != nil {
		t.Fatal(err)
	}

	server := testServer()
	server.crawlClient = &http.Client{
		Transport: &crawlTestTransport{target: targetURL},
	}
	return server
}

func crawlPage(t *testing.T, server *Server, pageURL, userAgent string) *httptest.ResponseRecorder {
	t.Helper()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/page?url="+url.QueryEscape(pageURL), nil)
	if userAgent != "" {
		request.Header.Set("User-Agent", userAgent)
	}
	server.handlePageCrawl(recorder, request)
	return recorder
}

func TestPageCrawlSuccess(t *testing.T) {
	server := newCrawlTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != "test-agent" {
			t.Errorf("expected user agent %q, got %q", "test-agent", got)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, `<!doctype html>
<html>
<head><title>Test article</title></head>
<body>
<article>
<h1>Test article</h1>
<p>Hello readability world. This is the first paragraph with enough text for extraction.</p>
<p>This is the second paragraph with more text to make the article look real.</p>
</article>
</body>
</html>`)
	})

	recorder := crawlPage(t, server, "http://example.com/article", "test-agent")
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	var response map[string]string
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(response["content"], "Hello readability world") {
		t.Fatalf("expected extracted content, got %q", response["content"])
	}
}

func TestPageCrawlEmptyBody(t *testing.T) {
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	server := newCrawlTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	})

	recorder := crawlPage(t, server, "http://example.com/empty", "")
	if recorder.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", recorder.Code)
	}
}

func TestPageCrawlUpstreamError(t *testing.T) {
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	server := newCrawlTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	recorder := crawlPage(t, server, "http://example.com/missing", "")
	if recorder.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", recorder.Code)
	}
}

func TestPageCrawlRejectsInternalRedirect(t *testing.T) {
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://127.0.0.1/secret", http.StatusFound)
	}))
	t.Cleanup(target.Close)

	targetURL, err := url.Parse(target.URL)
	if err != nil {
		t.Fatal(err)
	}

	server := testServer()
	server.crawlClient.Transport = &crawlTestTransport{target: targetURL}

	recorder := crawlPage(t, server, "http://example.com/article", "")
	if recorder.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", recorder.Code)
	}
}

func TestFeedRefreshPlan(t *testing.T) {
	server := testServer()
	db := server.Storage.(*localStorage).storage
	db.UpdateSettings(model.UpdateSettingsParams{RefreshRate: new(int64(60))})
	feed := db.CreateFeed(model.CreateFeedParams{Title: "Plan Feed", FeedLink: "http://plan.example/feed"})
	now := time.Now().UTC()
	db.CreateItems([]model.Item{
		{GUID: "a", FeedId: feed.Id, Title: "a", Date: now.Add(-2 * time.Hour)},
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/api/feeds/refresh_plan", nil)
	server.Handler().ServeHTTP(recorder, request)
	if recorder.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Result().StatusCode)
	}
	var body struct {
		RefreshRate int64 `json:"refresh_rate"`
		AutoRefresh bool  `json:"auto_refresh"`
		Feeds       []struct {
			FeedID          int64  `json:"feed_id"`
			WeeklyItems     int    `json:"weekly_items"`
			IntervalSeconds int64  `json:"interval_seconds"`
			Title           string `json:"title"`
		} `json:"feeds"`
	}
	if err := json.NewDecoder(recorder.Result().Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.RefreshRate != 60 || !body.AutoRefresh {
		t.Errorf("unexpected plan meta: %+v", body)
	}
	if len(body.Feeds) != 1 || body.Feeds[0].Title != "Plan Feed" || body.Feeds[0].WeeklyItems != 1 {
		t.Fatalf("unexpected feeds: %+v", body.Feeds)
	}
	if body.Feeds[0].IntervalSeconds != 24*60*60 {
		t.Errorf("expected 24h interval for 1 weekly item, got %d", body.Feeds[0].IntervalSeconds)
	}
}

func TestPageCrawlRejectsInternalURL(t *testing.T) {
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	server := testServer()
	recorder := crawlPage(t, server, "http://127.0.0.1:7000/secret", "")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
}
