# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A full-text search engine for Lost Art Press "Open Wire" blog post comments. Scrapes comments from blog.lostartpress.com, stores them in an SQLite FTS5 virtual table, and serves a web search interface. Deployed to Fly.io.

## Build & Run Commands

**Build requirement:** CGo is required. Always use the `fts5` build tag for SQLite FTS5 support.

```sh
# Build
go build -tags fts5 .

# Run the web server (listens on :8080, or PORT env var)
go run -tags fts5 .

# Populate the database (scrapes from blog.lostartpress.com)
go run -tags fts5 . -load

# Full database rebuild (deletes and recreates db.db, then scrapes)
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

- **lapdb** — Database layer. Opens SQLite with WAL mode and FTS5. `LoadDB()` orchestrates scraping and inserting. `ScrubMatch()` sanitizes user search input by stripping non-alphanumeric characters to prevent FTS5 query syntax errors.
- **lapscrape** — Web scraper using Colly. `OpenWires()` paginates through the Open Wire category to collect post URLs. `ScrapeOpenWireComments()` visits each post and extracts comments with their reply hierarchy (nested `depth-N` levels).
- **lapweb** — HTTP server using `net/http`. Templates and static assets are embedded via `//go:embed`. The search handler uses `index.html` for empty queries and `search.html` for results. FTS5 `highlight()` is used for result snippets.

`main.go` is the entrypoint: `-load` flag triggers scraping, otherwise starts the web server.

## Database

Schema is in `maint/001-sqlite.sql` — a single FTS5 virtual table `fts_comments` with columns: author, time, url, inreplytourl, content. The database file `db.db` is gitignored but included in the Docker image at deploy time.

## Deployment

CI runs daily via `.github/workflows/daily-deploy.yml`: rebuilds the database from scratch by scraping, then deploys to Fly.io. Also triggers on push to main.
