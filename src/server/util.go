package server

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/sangtd05/ocrss/src/client"
)

func newCrawlClient() *http.Client {
	httpClient := client.NewBuilder().SafeDial().Build()
	httpClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("stopped after 10 redirects")
		}
		if _, err := validateFetchURL(req.URL.String()); err != nil {
			return err
		}
		return nil
	}
	return httpClient
}

func validateFetchURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("unsupported scheme %q", parsed.Scheme)
	}
	if parsed.Hostname() == "" {
		return nil, fmt.Errorf("missing host")
	}
	if client.IsInternalURL(raw) {
		return nil, fmt.Errorf("internal address %q is not allowed", parsed.Hostname())
	}
	return parsed, nil
}

func isInternalFromURL(urlStr string) bool {
	return client.IsInternalURL(urlStr)
}
