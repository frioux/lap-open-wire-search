#!/bin/sh

set -ex

rm -f db.db
sqlite3 db.db < maint/001-sqlite.sql
go run -tags fts5 . -load
