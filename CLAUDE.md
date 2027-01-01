# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A full-text search engine for Lost Art Press "Open Wire" blog post comments. Fetches comments from blog.lostartpress.com via the WordPress.com REST API, stores them in an SQLite FTS5 virtual table, and serves a web search interface. Deployed to Fly.io.

## Build & Run Commands

**Build requirement:** CGo is required. Always use the `fts5` build tag for SQLite FTS5 support.

```sh
# Build
go build -tags fts5 .

# Run the web server (listens on :8080, or PORT env var)
go run -tags fts5 .

# Populate the database (fetches from the WordPress.com API; takes several minutes)
go run -tags fts5 . -load

# Full database rebuild (deletes and recreates db.db, then loads)
./maint/create-db.sh

# Run all tests
go test -tags fts5 ./...

# Run a single test
go test -tags fts5 ./internal/lapdb/ -run TestScrubMatch

# Run fuzz tests (requires db2.db in internal/lapdb/)
go test -tags fts5 ./internal/lapdb/ -fuzz FuzzScrubMatch
```

## Architecture

Three internal packages under `internal/`:

- **lapdb** — Database layer. Opens SQLite with WAL mode and FTS5. `LoadDB()` fetches and inserts all comments in one transaction. `ScrubMatch()` sanitizes user search input by stripping non-alphanumeric characters to prevent FTS5 query syntax errors.
- **lapscrape** — Client for the public WordPress.com REST API (v1.1), used because the blog's HTML is behind a Cloudflare challenge. `ScrapeOpenWireComments()` lists the posts in the Open Wire category, then fetches each post's comments. Requests are paced and retried because the API rate limits bursts.
- **lapweb** — HTTP server using `net/http`. Templates and static assets are embedded via `//go:embed`. The search handler uses `index.html` for empty queries and `search.html` for results. FTS5 `highlight()` is used for result snippets.

`main.go` is the entrypoint: `-load` flag loads the database, otherwise starts the web server.

## Database

Schema is in `maint/001-sqlite.sql` — a single FTS5 virtual table `fts_comments` with columns: author, time, url, inreplytourl, content. The database file `db.db` is gitignored but included in the Docker image at deploy time.

## Deployment

CI runs daily via `.github/workflows/daily-deploy.yml`: rebuilds the database from scratch from the API, then deploys to Fly.io. Also triggers on push to main.
