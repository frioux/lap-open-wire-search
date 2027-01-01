#!/bin/sh
# Builds the static site into _site/ from site/ and db.db. Run from the repo root.
set -ex

sqlite_wasm_version=3.55.0-build1

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

rm -rf _site
mkdir -p _site/sqlite-wasm
cp site/* _site/
rm _site/*.test.mjs

# sqlite-wasm: only the ESM entry, the modules it imports, and the wasm.
npm pack --pack-destination "$tmp" "@sqlite.org/sqlite-wasm@$sqlite_wasm_version"
tar -xzf "$tmp"/*.tgz -C "$tmp"
for f in index.mjs sqlite3-bundler-friendly-CKJF5XEn.mjs sqlite3-worker1-promiser.mjs sqlite3.wasm; do
	cp "$tmp/package/dist/$f" _site/sqlite-wasm/
done

# Work on a copy (with any un-checkpointed WAL) so db.db is never modified.
# sqlite3_deserialize can't open a WAL-mode image, hence journal_mode=DELETE.
test -s db.db
cp db.db "$tmp/db.db"
if [ -f db.db-wal ]; then
	cp db.db-wal "$tmp/db.db-wal"
fi
sqlite3 -bail "$tmp/db.db" "PRAGMA journal_mode=DELETE; INSERT INTO fts_comments(fts_comments) VALUES('optimize'); VACUUM;"
# Header bytes 18 and 19 are the file format versions: 1 is rollback journal, 2 is WAL.
test "$(od -An -j18 -N2 -tu1 "$tmp/db.db" | tr -d ' \n')" = 11
gzip -9 -n -c "$tmp/db.db" >_site/db.db.gz
