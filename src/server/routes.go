package server

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/sangtd05/ocrss/src/content/htmlutil"
	"github.com/sangtd05/ocrss/src/content/readability"
	"github.com/sangtd05/ocrss/src/content/sanitizer"
	"github.com/sangtd05/ocrss/src/content/silo"
	"github.com/sangtd05/ocrss/src/parser/opml"
	"github.com/sangtd05/ocrss/src/server/middleware"
	"github.com/sangtd05/ocrss/src/storage/model"
	"golang.org/x/net/html/charset"
)

func decodeIconDataURL(raw string) (model.Icon, error) {
	comma := strings.Index(raw, ",")
	if comma < 0 {
		return nil, fmt.Errorf("invalid icon data")
	}
	header := raw[:comma]
	if !strings.HasPrefix(header, "data:image/") || !strings.Contains(header, ";base64") {
		return nil, fmt.Errorf("invalid icon data url")
	}
	data, err := base64.StdEncoding.DecodeString(raw[comma+1:])
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > 512*1024 {
		return nil, fmt.Errorf("invalid icon size")
	}
	if contentType := http.DetectContentType(data); !strings.HasPrefix(contentType, "image/") {
		return nil, fmt.Errorf("unsupported icon content type: %s", contentType)
	}
	return model.Icon(data), nil
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("failed to write JSON:", err)
	}
}

func writeHTML(w http.ResponseWriter, status int, tmpl *template.Template, data any) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(status)
	if err := tmpl.Execute(w, data); err != nil {
		log.Println("failed to write HTML:", err)
	}
}

func (s *Server) Handler() http.Handler {
	staticFS := http.FileServer(http.FS(s.StaticFS))

	secure := func(next http.HandlerFunc) http.HandlerFunc {
		if s.Auth == nil {
			return next
		}
		return s.Auth.Middleware(next)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", s.handleIndex)
	mux.HandleFunc("/login", s.handleLogin)
	mux.HandleFunc("/static/{path...}", http.StripPrefix("/static/", staticFS).ServeHTTP)
	mux.HandleFunc("/fever/", s.handleFever)
	mux.HandleFunc("/manifest.json", s.handleManifest)
	mux.HandleFunc("/api/status", secure(s.handleStatus))
	mux.HandleFunc("/api/storage", secure(s.handleStorage))
	mux.HandleFunc("/api/folders", secure(s.handleFolderList))
	mux.HandleFunc("/api/folders/{id}", secure(s.handleFolder))
	mux.HandleFunc("/api/feeds", secure(s.handleFeedList))
	mux.HandleFunc("/api/feeds/refresh", secure(s.handleFeedRefresh))
	mux.HandleFunc("/api/feeds/{id}/refresh", secure(s.handleFeedRefreshOne))
	mux.HandleFunc("/api/feeds/refresh_plan", secure(s.handleFeedRefreshPlan))
	mux.HandleFunc("/api/feeds/errors", secure(s.handleFeedErrors))
	mux.HandleFunc("/api/feeds/{id}", secure(s.handleFeed))
	mux.HandleFunc("/api/items", secure(s.handleItemList))
	mux.HandleFunc("/api/items/{id}", secure(s.handleItem))
	mux.HandleFunc("/api/settings", secure(s.handleSettings))
	mux.HandleFunc("/opml/import", secure(s.handleOPMLImport))
	mux.HandleFunc("/opml/export", secure(s.handleOPMLExport))
	mux.HandleFunc("/page", secure(s.handlePageCrawl))
	mux.HandleFunc("/api/image", secure(s.handleImage))
	mux.HandleFunc("/logout", secure(s.handleLogout))

	handler := middleware.Base(mux, s.BasePath)
	if _, ok := s.Storage.(*multiStorage); ok {
		inner := handler
		handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.TrimSpace(r.Header.Get("X-Remote-User")) == "" {
				http.Error(w, "missing user", http.StatusUnauthorized)
				return
			}
			inner.ServeHTTP(w, r)
		})
	}

	return middleware.Gzip(handler)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	isAuthenticated := false
	requiresAuth := false
	if s.Auth == nil {
		isAuthenticated = true
	} else {
		requiresAuth = true
		isAuthenticated = s.Auth.IsAuthenticated(r)
	}

	settings := s.db(r).GetSettings()
	if !isAuthenticated {
		settings = model.Settings{
			Language:  settings.Language,
			ThemeName: settings.ThemeName,
		}
	}

	writeHTML(w, http.StatusOK, s.Template.Lookup("index.html"), map[string]any{
		"settings":      settings.Map(),
		"authenticated": isAuthenticated,
		"requiresAuth":  requiresAuth,
		"version":       s.Version,
	})
}

func (s *Server) handleManifest(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"$schema":     "https://json.schemastore.org/web-manifest-combined.json",
		"name":        "yarrss!",
		"short_name":  "yarrss",
		"description": "yet another rss reader",
		"display":     "standalone",
		"start_url":   "/" + strings.TrimPrefix(s.BasePath, "/"),
		"icons": []map[string]any{
			{
				"src":   s.BasePath + "/static/favicon.png",
				"sizes": "64x64",
				"type":  "image/png",
			},
		},
	})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	var running int32
	if s.Scheduler != nil {
		running = s.Scheduler.FeedsPending()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"running": running,
		"refresh": s.Scheduler != nil,
		"stats":   s.db(r).FeedStats(),
	})
}

func (s *Server) handleStorage(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.db(r).StorageSize())
}

func (s *Server) handleFolderList(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.db(r).ListFolders())
	case http.MethodPost:
		var body FolderCreateForm
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			log.Print(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if len(body.Title) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Folder title missing."})
			return
		}
		writeJSON(w, http.StatusCreated, s.db(r).CreateFolder(body.Title))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleFolder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodPut:
		var body FolderUpdateForm
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			log.Print(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		s.db(r).UpdateFolder(id, model.UpdateFolderParams{
			Title:      body.Title,
			IsExpanded: body.IsExpanded,
			Position:   body.Position,
		})
		w.WriteHeader(http.StatusOK)
	case http.MethodDelete:
		s.db(r).DeleteFolder(id)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleFeedRefresh(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		if s.Scheduler != nil {
			s.Scheduler.RefreshFeeds()
		}
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleFeedRefreshOne(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if s.Scheduler != nil {
		s.Scheduler.RefreshFeed(s.db(r), id)
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleFeedErrors(w http.ResponseWriter, r *http.Request) {
	errors := make(map[int64]string)
	states, err := s.db(r).ListFeedStates()
	if err == nil {
		for _, state := range states {
			if state.LastError != "" {
				errors[state.FeedID] = state.LastError
			}
		}
	}
	writeJSON(w, http.StatusOK, errors)
}

func (s *Server) handleFeedList(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.db(r).ListFeeds())
	case http.MethodPost:
		var form FeedCreateForm
		if err := json.NewDecoder(r.Body).Decode(&form); err != nil {
			log.Print(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		feedLink := FeedLink{URL: form.Url, Title: form.Title}
		result, err := s.Ingestor.AddFeed(r.Context(), s.db(r), feedLink)
		switch {
		case err != nil:
			log.Printf("Faild to discover feed for %s: %s", feedLink.URL, err)
			writeJSON(w, http.StatusInternalServerError, nil)
		case len(result.Choices) > 0:
			writeJSON(
				w,
				http.StatusOK,
				map[string]any{"status": "multiple", "choice": result.Choices},
			)
		case result.Feed != nil:
			feed := result.Feed
			s.db(r).UpdateFeed(
				feed.Id,
				model.UpdateFeedParams{FolderID: model.SetNullable(form.FolderID)},
			)
			feed.FolderId = form.FolderID
			writeJSON(w, http.StatusOK, map[string]any{
				"status": "success",
				"feed":   feed,
			})
		default:
			writeJSON(w, http.StatusNoContent, nil)
		}

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleFeed(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodPut:
		feed := s.db(r).GetFeed(id)
		if feed == nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		body := make(map[string]any)
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			log.Print(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		params := model.UpdateFeedParams{}
		if title, ok := body["title"]; ok && title != nil {
			if reflect.TypeOf(title).Kind() == reflect.String {
				t := title.(string)
				params.Title = &t
			}
		}
		if f_id, ok := body["folder_id"]; ok {
			if f_id == nil {
				params.FolderID = model.SetNullable[int64](nil)
			} else if reflect.TypeOf(f_id).Kind() == reflect.Float64 {
				folderId := int64(f_id.(float64))
				params.FolderID = model.SetNullable(&folderId)
			}
		}
		if link, ok := body["feed_link"]; ok && link != nil {
			if reflect.TypeOf(link).Kind() == reflect.String {
				l := link.(string)
				params.FeedLink = &l
			}
		}
		if pos, ok := body["position"]; ok && pos != nil {
			if reflect.TypeOf(pos).Kind() == reflect.Float64 {
				position := int(pos.(float64))
				params.Position = &position
			}
		}
		if iconVal, ok := body["icon"]; ok {
			if iconVal == nil {
				params.Icon = model.SetNullable[model.Icon](nil)
			} else if iconStr, ok := iconVal.(string); ok {
				icon, err := decodeIconDataURL(iconStr)
				if err != nil {
					writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid icon."})
					return
				}
				params.Icon = model.SetNullable(&icon)
			} else {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid icon."})
				return
			}
		}
		s.db(r).UpdateFeed(id, params)
		w.WriteHeader(http.StatusOK)
	case http.MethodDelete:
		s.db(r).DeleteFeed(id)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		item := s.db(r).GetItem(id)
		if item == nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		// runtime fix for relative links
		if !htmlutil.IsAPossibleLink(item.Link) {
			if feed := s.db(r).GetFeed(item.FeedId); feed != nil {
				item.Link = htmlutil.AbsoluteUrl(item.Link, feed.Link)
			}
		}

		item.Content = sanitizer.Sanitize(item.Link, item.Content)
		for i, link := range item.MediaLinks {
			item.MediaLinks[i].Description = sanitizer.Sanitize(item.Link, link.Description)
		}

		writeJSON(w, http.StatusOK, item)
	case http.MethodPut:
		var body ItemUpdateForm
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			log.Print(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if body.Status != nil {
			s.db(r).UpdateItem(id, model.UpdateItemParams{Status: body.Status})
		}
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleItemList(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		perPage := 20
		query := r.URL.Query()

		filter := model.ItemFilter{}
		if folderID, err := strconv.ParseInt(query.Get("folder_id"), 10, 64); err == nil {
			filter.FolderID = &folderID
		}
		if feedID, err := strconv.ParseInt(query.Get("feed_id"), 10, 64); err == nil {
			filter.FeedID = &feedID
		}
		if after, err := strconv.ParseInt(query.Get("after"), 10, 64); err == nil {
			filter.After = &after
		}
		if status := query.Get("status"); len(status) != 0 {
			statusValue := model.StatusValues[status]
			filter.Status = &statusValue
		}
		if search := query.Get("search"); len(search) != 0 {
			filter.Search = &search
		}
		newestFirst := query.Get("oldest_first") != "true"

		items := s.db(r).ListItems(filter, perPage+1, newestFirst, true)
		hasMore := false
		if len(items) == perPage+1 {
			hasMore = true
			items = items[:perPage]
		}

		for i, item := range items {
			if item.Title == "" {
				text := htmlutil.ExtractText(item.Content)
				items[i].Title = htmlutil.TruncateText(text, 140)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"list":     items,
			"has_more": hasMore,
		})
	case http.MethodPut:
		filter := model.MarkFilter{}

		query := r.URL.Query()
		if folderID, err := strconv.ParseInt(query.Get("folder_id"), 10, 64); err == nil {
			filter.FolderID = &folderID
		}
		if feedID, err := strconv.ParseInt(query.Get("feed_id"), 10, 64); err == nil {
			filter.FeedID = &feedID
		}
		s.db(r).MarkItemsRead(filter)
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.db(r).GetSettings())
	case http.MethodPut:
		var params model.UpdateSettingsParams
		if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if params.ThemeName != nil {
			switch *params.ThemeName {
			case "system", "light", "sepia", "night":
			default:
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}
		store := s.db(r)
		if store.UpdateSettings(params) {
			if s.Scheduler != nil && params.RefreshRate != nil {
				s.Scheduler.SetRefreshRate(*params.RefreshRate)
			}
			writeJSON(w, http.StatusOK, store.GetSettings())
		} else {
			w.WriteHeader(http.StatusBadRequest)
		}
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleOPMLImport(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		file, _, err := r.FormFile("opml")
		if err != nil {
			log.Printf("Failed to open OPML: %s", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if err := s.Ingestor.AddOPML(r.Context(), s.db(r), file); err != nil {
			log.Printf("Failed to ingest OPML: %s", err)
			// TODO: separate error
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleOPMLExport(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		filename := fmt.Sprintf("subscriptions_%s.opml", time.Now().Format("2006-01-02_15-04-05"))
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

		doc := opml.Folder{}

		feedsByFolderID := make(map[int64][]*model.Feed)
		for _, feed := range s.db(r).ListFeeds() {
			if feed.FolderId == nil {
				doc.Feeds = append(doc.Feeds, opml.Feed{
					Title:   feed.Title,
					FeedUrl: feed.FeedLink,
					SiteUrl: feed.Link,
				})
			} else {
				id := *feed.FolderId
				feedsByFolderID[id] = append(feedsByFolderID[id], &feed)
			}
		}

		for _, folder := range s.db(r).ListFolders() {
			folderFeeds := feedsByFolderID[folder.Id]
			if len(folderFeeds) == 0 {
				continue
			}
			opmlfolder := opml.Folder{Title: folder.Title}
			for _, feed := range folderFeeds {
				opmlfolder.Feeds = append(opmlfolder.Feeds, opml.Feed{
					Title:   feed.Title,
					FeedUrl: feed.FeedLink,
					SiteUrl: feed.Link,
				})
			}
			doc.Folders = append(doc.Folders, opmlfolder)
		}

		w.Write([]byte(doc.OPML()))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handlePageCrawl(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	url = silo.RedirectURL(url)

	if content := silo.VideoIFrame(url); content != "" {
		writeJSON(w, http.StatusOK, map[string]string{
			"content": sanitizer.Sanitize(url, content),
		})
		return
	}
	parsedURL, err := validateFetchURL(url)
	if err != nil {
		log.Printf("rejected crawl URL %s from %s: %s", url, r.RemoteAddr, err)
		http.Error(w, "", http.StatusBadRequest)
		return
	}
	url = parsedURL.String()

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, url, nil)
	if err != nil {
		log.Printf("failed to construct request for %s: %s", url, err)
		http.Error(w, "", http.StatusBadRequest)
		return
	}
	if userAgent := r.UserAgent(); userAgent != "" {
		req.Header.Set("User-Agent", userAgent)
	}
	res, err := s.crawlClient.Do(req)
	if err != nil {
		log.Printf("failed to fetch %s: %s", url, err)
		http.Error(w, "", http.StatusBadGateway)
		return
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		log.Printf("failed to fetch %s: status %d", url, res.StatusCode)
		http.Error(w, "", http.StatusBadGateway)
		return
	}

	var body io.Reader = res.Body
	contentType := res.Header.Get("Content-Type")
	if strings.Contains(contentType, "charset") {
		body, err = charset.NewReader(res.Body, contentType)
		if err != nil {
			log.Printf("failed to decode body from %s: %s", url, err)
			http.Error(w, "", http.StatusBadGateway)
			return
		}
	}

	content, err := readability.ExtractContent(body)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]string{
			"content": "error: " + err.Error(),
		})
		return
	}
	content = sanitizer.Sanitize(url, content)
	writeJSON(w, http.StatusOK, map[string]string{
		"content": content,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		username := r.FormValue("username")
		password := r.FormValue("password")
		if s.Auth == nil || !s.Auth.Authenticate(w, username, password) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if s.Auth != nil {
		s.Auth.Logout(w)
	}
	w.WriteHeader(http.StatusNoContent)
}
