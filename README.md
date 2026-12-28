# ocrss

RSS reader for OpenCloud. Integrated with the OpenCloud web extension `web/`.

![Screenshot](picture.png)

## Components

- `cmd/ocrss` and `src/` — Go backend (JSON API only, no embedded web UI), feed parser, fetcher, readability, sanitizer, worker and storage (MySQL, PostgreSQL, SQLite) from yarrss.
- `web/` — Vue 3 extension for OpenCloud, installed as the `rss` web app; this is the only UI.
- `deploy/Dockerfile` — multi-stage container image, published to `ghcr.io/sangtd05/ocrss`.

## Backend features

- RSS, Atom, RDF and JSON feeds with charset handling, URL fixing and media extraction
- HTML sanitizer with allowlist, lazy images, and YouTube/Vimeo iframe support
- Image proxy (`/api/image`) for same-origin article thumbnails and inline images; images are cached as blob URLs in the extension to fit the OpenCloud CSP
- Readability full article extraction (`Read here` / `/page`)
- Adaptive refresh schedule per feed, conditional HTTP (ETag / Last-Modified), automatic backoff for quiet feeds
- Error tracking per feed, refresh plan endpoint, manual refresh
- Per-user settings: themes, layout, reader font/size, widths, unread-hide-empty, refresh interval, retention
- Custom feed icons (emoji/image upload converted to 64x64 PNG), feed/folder ordering
- OPML import/export, full text search, starred/unread/read states, Fever API

## OpenCloud integration

OpenCloud authenticates requests at its proxy and forwards them to the backend; the backend itself has no login layer.

`proxy.yaml`:

```yaml
additional_policies:
  - name: default
    routes:
      - endpoint: /news/
        backend: http://ocrss:8096
        remote_user_header: X-Remote-User
        skip_x_access_token: true
```

The extension calls `/news/api/...` and `/news/opml/...` with the authenticated OpenCloud client. Username is taken from the proxy-injected `X-Remote-User` header. Missing header is rejected with `401`.

Each OpenCloud user gets isolated data and settings. MySQL and PostgreSQL use one database with prefixed tables per user (`u_<hash>_folders`, `u_<hash>_feeds`, `u_<hash>_items`, `u_<hash>_settings`, `u_<hash>_feed_states`); SQLite keeps one database file per user in a directory. Users are tracked in `ocrss_users`; per-user schema is created lazily on first request. The worker refreshes due feeds and runs retention cleanup for every registered user using that user's own refresh schedule and settings.

## Storage

`OCRSS_DB` accepts three backends:

| URL | Layout |
| --- | --- |
| `mysql://user:pass@host:3306/db` | Prefixed tables in one database |
| `postgres://user:pass@host:5432/db?sslmode=disable` | Prefixed tables in one database |
| `sqlite:///absolute/dir` | `ocrss.db` registry plus one `u_<hash>_db` file per user |

SQLite uses the pure-Go `modernc.org/sqlite` driver, so the binary stays static (`CGO_ENABLED=0`) for all targets. Point `sqlite:///dir` at a writable persistent directory; WAL mode is enabled and the directory must not live on NFS/SMB. SQLite is single-process: run one ocrss instance per directory.

## Web UI

- Three columns: subscriptions, article list, reader
- Article list width is resizable by dragging the divider; saved to `item_list_width` (double-click divider resets to 380px)
- Selecting a feed or folder opens the Unread view by default
- Themes: system, light, sepia, night (night uses the Calino default dark palette)

## Environment

| Variable | Default | Description |
| --- | --- | --- |
| `OCRSS_ADDR` | `0.0.0.0:8096` | Listen address |
| `OCRSS_BASE` | `/news` | URL prefix |
| `OCRSS_DB` | required | `mysql://user:pass@host:3306/db`, `postgres://user:pass@host:5432/db`, or `sqlite:///dir` |
| `OCRSS_CLIENT_TIMEOUT` | `30s` | HTTP timeout for feed/page fetches |
| `OCRSS_LOGFILE` | stdout | Log file |

## Build

```bash
go build ./cmd/ocrss
cd web && pnpm install && pnpm check:types && pnpm build
```

Storage tests run SQLite by default and PostgreSQL/MySQL through containers when the images are set:

```bash
go test -short ./...
OCRSS_POSTGRES_TEST_IMAGE=postgres:17-alpine OCRSS_MYSQL_TEST_IMAGE=mysql:8.4 go test ./src/storage/tests/ -count=1
```

## License

Apache-2.0. See `LICENSE`. Backend code originates from yarrss/yarr; original copyright and MIT license retained in `LICENSE-MIT`. Readability code is Apache-2.0, see `src/content/readability/LICENSE`.
