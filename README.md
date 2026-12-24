# ocrss

RSS reader for OpenCloud. The backend is ported from [yarrss](https://github.com/sangtd05/yarrss) (MIT, itself a fork of yarr), adapted to MySQL only and integrated with the OpenCloud web extension `web/`.

## Components

- `cmd/ocrss` and `src/` — Go backend, feed parser, fetcher, readability, sanitizer, worker and MySQL storage from yarrss.
- `web/` — Vue 3 extension for OpenCloud, installed as the `rss` web app.
- `deploy/Dockerfile` — multi-stage container image, published to `ghcr.io/sangtd05/ocrss`.

## Backend features

- RSS, Atom, RDF and JSON feeds with charset handling, URL fixing and media extraction
- HTML sanitizer with allowlist, lazy images, and YouTube/Vimeo iframe support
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

The extension calls `/news/api/...` and `/news/opml/...` with the authenticated OpenCloud client. The current backend is single-library: all authenticated OpenCloud users share the same feeds.

## Environment

| Variable | Default | Description |
| --- | --- | --- |
| `OCRSS_ADDR` | `0.0.0.0:8096` | Listen address |
| `OCRSS_BASE` | `/news` | URL prefix |
| `OCRSS_DB` | required | MySQL URL, `mysql://user:pass@host:3306/db` |
| `OCRSS_CLIENT_TIMEOUT` | `30s` | HTTP timeout for feed/page fetches |
| `OCRSS_LOGFILE` | stdout | Log file |

## Build

```bash
go build ./cmd/ocrss
cd web && pnpm install && pnpm check:types && pnpm build
```

## License

MIT. Backend code originates from yarrss/yarr; original copyright and MIT license retained in `LICENSE`. Readability code is Apache-2.0, see `src/content/readability/LICENSE`.
