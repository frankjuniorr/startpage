# Startpage (home)

The browser start page of a homelab: clock, search, links by group with live status, and the load of
each machine. It is a small front-end over a running [Homepage](https://gethomepage.dev) instance,
which keeps the service credentials and widgets.

## How it works

| Piece | What it does |
|---|---|
| `web/` | Preact + TypeScript, served by nginx, which also proxies `/api` |
| `api/` | Go. Keeps the links in PostgreSQL and collects live data from Homepage in the background |

The live data comes from Homepage's **internal, undocumented** HTTP API (checked with v2.11.0); every
assumption about it lives in `api/internal/homepage`. Only a few derived fields reach the browser.

There is **no authentication**: anyone who can reach the page can edit the links and see the
dashboard, including who is at home. Run it only on a
private network.

## API

| Route | |
|---|---|
| `GET /api/links` | `{revision, links}` |
| `PUT /api/links` | replaces the list; a stale `revision` gets `409` |
| `GET /api/live` | status, texts, machines and weather |
| `GET /api/dashboard` | machines and house, for the dashboard page |
| `POST /api/dashboard/summary` | what the Home Assistant agent says; reused for 15 min (`?force=true`: at least 1 min) |
| `GET /api/version`, `/healthz`, `/readyz` | |

## Settings (API)

| Variable | Default |
|---|---|
| `STARTPAGE_DATABASE_URL` | required |
| `STARTPAGE_HOMEPAGE_URL` | `http://homepage.homepage.svc:3000` |
| `STARTPAGE_HOMEPAGE_HOST` | `Host` header listed in `HOMEPAGE_ALLOWED_HOSTS` |
| `STARTPAGE_SEED_FILE` | JSON with the initial links, loaded only into a new database |
| `STARTPAGE_REFRESH` | `30s` |
| `STARTPAGE_HA_URL`, `STARTPAGE_HA_TOKEN` | optional: Home Assistant on the dashboard |
| `STARTPAGE_HA_AGENT` | conversation entity (default agent if empty) |

The web image takes `STARTPAGE_API_UPSTREAM` and `NGINX_RESOLVER`.

## Development

```bash
just local     # both images and a throwaway PostgreSQL on http://localhost:8089
just test      # set STARTPAGE_TEST_DATABASE_URL to include the database tests
just lint
just release X.Y.Z
```
