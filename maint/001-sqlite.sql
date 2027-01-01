-- The database version. Bump it whenever a change means existing databases
-- must be reloaded: a schema change here, or a change to what the loader
-- stores (internal/lapscrape, internal/lapdb). A push to main reuses the
-- published database only while its version matches this one.
PRAGMA user_version = 1;

CREATE VIRTUAL TABLE fts_comments USING fts5(
        author,
        time,
        url,
        inreplytourl,
        content
);
