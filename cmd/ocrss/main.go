package main

import (
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/sangtd05/ocrss/src/assets"
	"github.com/sangtd05/ocrss/src/client"
	"github.com/sangtd05/ocrss/src/platform"
	"github.com/sangtd05/ocrss/src/server"
	"github.com/sangtd05/ocrss/src/storage"
	"github.com/sangtd05/ocrss/src/worker"
)

var Version = "dev"
var GitHash = "unknown"

func opt(envVar, defaultValue string) string {
	if value := os.Getenv(envVar); value != "" {
		return value
	}
	return defaultValue
}

func resolveDuration(raw string) (time.Duration, error) {
	if raw == "" {
		raw = "30s"
	}
	duration, err := time.ParseDuration(raw)
	if err != nil {
		return 0, err
	}
	if duration <= 0 {
		return 0, fmt.Errorf("must be greater than zero")
	}
	return duration, nil
}

func redactDB(db string) string {
	if u, err := url.Parse(db); err == nil && u.User != nil {
		return u.Redacted()
	}
	return db
}

func main() {
	platform.FixConsoleIfNeeded()

	var addr, basepath, db, clientTimeout, logfile string
	var ver bool

	flag.CommandLine.SetOutput(os.Stdout)
	flag.StringVar(&addr, "addr", opt("OCRSS_ADDR", "0.0.0.0:8096"), "listen address (env: OCRSS_ADDR)")
	flag.StringVar(&basepath, "base", opt("OCRSS_BASE", "/news"), "url path prefix (env: OCRSS_BASE)")
	flag.StringVar(&db, "db", opt("OCRSS_DB", ""), "database URL: mysql://..., postgres://... or sqlite:///dir (env: OCRSS_DB)")
	flag.StringVar(&logfile, "log-file", opt("OCRSS_LOGFILE", ""), "log file path, defaults to stdout (env: OCRSS_LOGFILE)")
	flag.StringVar(&clientTimeout, "client-timeout", opt("OCRSS_CLIENT_TIMEOUT", "30s"), "HTTP timeout for feed and page fetches (env: OCRSS_CLIENT_TIMEOUT)")
	flag.BoolVar(&ver, "version", false, "print version and exit")
	flag.Parse()

	if ver {
		fmt.Printf("%s (%s)\n", Version, GitHash)
		return
	}

	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	if logfile != "" {
		file, err := os.OpenFile(logfile, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0600)
		if err != nil {
			log.Fatal("Failed to setup log file: ", err)
		}
		defer file.Close()
		log.SetOutput(file)
	} else {
		log.SetOutput(os.Stdout)
	}

	if db == "" {
		log.Fatal("OCRSS_DB is required: mysql://user:pass@host:3306/db, postgres://user:pass@host:5432/db, or sqlite:///dir")
	}
	log.Printf("using db %s", redactDB(db))

	store, err := storage.NewMulti(db)
	if err != nil {
		log.Fatal("Failed to initialise database: ", err)
	}
	defer store.Close()

	timeoutDuration, err := resolveDuration(clientTimeout)
	if err != nil {
		log.Fatal("Invalid client timeout: ", err)
	}
	httpTimeout := client.DefaultTimeout()
	httpTimeout.Request = timeoutDuration
	httpTimeout.ResponseHeader = 0
	httpClient := client.NewBuilder().
		SafeDial().
		Timeout(httpTimeout).
		Middleware(
			client.UserAgent("ocrss/"+Version),
			client.ConditionalRequests(worker.NewMultiFeedStateStore()),
		).
		Build()

	srv := server.NewServer(addr)
	srv.Version = Version
	srv.StaticFS = assets.StaticFS()
	srv.Template = assets.Templates()
	if basepath != "" {
		srv.BasePath = "/" + strings.Trim(basepath, "/")
	}

	wrk := worker.NewMultiWorker(store, httpClient)
	srv.Storage = server.NewMultiStorageProvider(store)
	srv.Scheduler = wrk
	srv.Ingestor = wrk

	log.Printf("starting ocrss at %s", srv.GetAddr())
	wrk.StartFeedCleaner()
	wrk.SetRefreshRate(1)
	platform.Start(srv)
}
