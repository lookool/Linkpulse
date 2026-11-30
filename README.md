# LinkPulse
[![CI](https://github.com/lookool/Linkpulse/actions/workflows/ci.yml/badge.svg)](https://github.com/lookool/Linkpulse/actions/workflows/ci.yml)
A small Go URL-shortening service with persistent visit metrics, a browser interface and a JSON API. Uses only the standard library.

## Run
Requires Go 1.23+. Run `go run .` and open http://127.0.0.1:8080. Run `go test ./...` for tests.

## Preview

![LinkPulse Dashboard](docs/dashboard.png)

## API
- `POST /api/links` with `{"url":"https://example.com"}` creates a link.
- `GET /r/{id}` redirects and counts visits.
- `GET /api/links/{id}` returns destination and visit count.

The mutex serializes writes; a temporary file is renamed to persist updates. Data survives restarts. Configure `DATA_FILE` and `ADDR` through environment variables. Intended for a single local process. Public deployment needs authentication, rate limiting, abuse moderation, and a database for multiple replicas. Counts are requests, not unique visitors.

## Dashboard
Manage links, filter by alias or destination, copy and delete redirects, and view total and seven-day UTC visit counts. The dashboard supports light and dark themes. Existing JSON stores remain compatible; old visits are retained in totals but cannot be reconstructed into daily history.

## Additional API endpoints
- `GET /api/links` lists all links as an object keyed by ID.
- `DELETE /api/links/{id}` removes a link (204).
- `POST /api/links` accepts an optional `alias` (3–48 ASCII letters, digits, underscores or hyphens; duplicates return 409).

This is a local single-user portfolio application, not an authenticated public shortening service. Deleting a link also removes its metrics. Daily traffic reflects existing links only.

## Project structure

- `main.go` — server configuration, persistence and route registration.
- `handlers.go` — HTTP handlers for links, redirects and the dashboard.
- `index.html` — dashboard markup.
- `static/css/style.css` — responsive layout and themes.
- `static/js/app.js` — API requests, metrics and link management.
- `main_test.go` — API and embedded asset tests.

Frontend assets are embedded in the Go binary. No Node.js build step is required.
