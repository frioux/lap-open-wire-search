CREATE TABLE raw_comments (
        author,
        time,
        url,
        inreplytourl,
        content
);

CREATE VIRTUAL TABLE fts_comments USING fts5(
        author,
        time,
        url,
        inreplytourl,
        content
);
