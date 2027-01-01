# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A full-text search engine for Lost Art Press "Open Wire" blog post comments. A Go loader fetches comments from blog.lostartpress.com via the WordPress.com REST API into an SQLite FTS5 table. The search UI is a static site on GitHub Pages (https://frioux.github.io/lap-open-wire-search/): the browser downloads the whole gzipped database and queries it in memory with SQLite WASM. There is no search server.

## Build & Run Commands

**Build requirement:** CGo is required. Always use the `fts5` build tag for SQLite FTS5 support.

```sh
# Full database rebuild (deletes and recreates db.db, then loads from the API; takes several minutes)
./maint/create-db.sh

# Build the static site into _site/ from site/ and db.db
./maint/build-site.sh

# Serve it locally
python3 -m http.server -d _site 8000

# Run all tests
go test -tags fts5 ./...
node --test site/*.test.mjs
```

## Architecture

- **main.go** — `-load` populates `db.db`; that is all the binary does.
- **internal/lapdb** — `LoadDB()` fetches and inserts all comments in one transaction and fails if too few were loaded.
- **internal/lapscrape** — Client for the public WordPress.com REST API (v1.1), used because the blog's HTML is behind a Cloudflare challenge. `ScrapeOpenWireComments()` lists the posts in the Open Wire category, then fetches each post's comments. Requests are paced and retried because the API rate limits bursts.
- **site/** — The static UI. `app.js` loads `db.db.gz` and the SQLite WASM build, runs the FTS5 query (with `highlight()`), and renders results from the `?q=` and `?advanced=on` URL parameters. `search.mjs` holds the pure helpers (`scrubMatch` strips non-alphanumerics so plain searches can't be FTS5 syntax errors) and is tested by `search.test.mjs`. All URLs are relative because Pages serves the site from a sub-path.
- **maint/build-site.sh** — Copies `site/` to `_site/`, fetches a pinned `@sqlite.org/sqlite-wasm`, and ships a vacuumed, non-WAL copy of `db.db` as `db.db.gz` (`sqlite3_deserialize` cannot open a WAL-mode image).
- **cmd/redirect** — Tiny server for the old Fly.io app (`lap-open-wire-search.fly.dev`): 301s every request to the Pages site, keeping the query string. `Dockerfile` and `fly.toml` build and run only this.

## Database

Schema is in `maint/001-sqlite.sql` — a single FTS5 virtual table `fts_comments` with columns: author, time, url, inreplytourl, content. The database file `db.db` is gitignored.

**Bump the database version** (`PRAGMA user_version` in `maint/001-sqlite.sql`) whenever you change the schema or what the loader stores (`internal/lapscrape`, `internal/lapdb`). A push to main reuses the already-published database unless its version differs from the one in the schema file, so without a bump the change won't show up until the next daily rebuild, and a schema change would deploy a site that doesn't match its database.

## Deployment

CI runs daily via `.github/workflows/daily-deploy.yml` (also on push to main): rebuilds the database from the API, builds the static site, and deploys it to GitHub Pages. A push skips the rebuild and reuses the published database when the database version is unchanged. The Fly.io redirect is not deployed by CI; run `fly deploy` by hand if `cmd/redirect` changes.
