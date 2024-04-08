#!/bin/sh

set -ex

rm -f db.db
sqlite3 db.db < maint/001-sqlite.sql
export COLLY_CACHE_DIR=.colly-cache/
go run -tags fts5 . -load
