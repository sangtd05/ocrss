package server

import (
	"io"
	"net/http"
	"strings"
)

const maxImageSize = 12 << 20

func (s *Server) handleImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	rawURL := r.URL.Query().Get("url")
	parsed, err := validateFetchURL(rawURL)
	if err != nil {
		http.Error(w, "invalid image url", http.StatusBadRequest)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, parsed.String(), nil)
	if err != nil {
		http.Error(w, "invalid image url", http.StatusBadRequest)
		return
	}
	req.Header.Set("Accept", "image/avif,image/webp,image/apng,image/*,*/*;q=0.8")
	req.Header.Set("User-Agent", r.UserAgent())
	if ref := r.URL.Query().Get("ref"); ref != "" {
		if refURL, err := validateFetchURL(ref); err == nil {
			req.Header.Set("Referer", refURL.String())
		}
	}
	res, err := s.crawlClient.Do(req)
	if err != nil {
		http.Error(w, "image fetch failed", http.StatusBadGateway)
		return
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		http.Error(w, "image fetch failed", http.StatusBadGateway)
		return
	}
	contentType := strings.ToLower(res.Header.Get("Content-Type"))
	if !strings.HasPrefix(contentType, "image/") && !strings.HasPrefix(contentType, "application/octet-stream") {
		http.Error(w, "unsupported image type", http.StatusUnsupportedMediaType)
		return
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxImageSize+1))
	if err != nil {
		http.Error(w, "image read failed", http.StatusBadGateway)
		return
	}
	if len(data) > maxImageSize {
		http.Error(w, "image too large", http.StatusRequestEntityTooLarge)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
