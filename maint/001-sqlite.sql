CREATE VIRTUAL TABLE fts_comments USING fts5(
        author,
        time,
        url,
        inreplytourl,
        content,
        hidden
);

CREATE TABLE scrape_history (
    last_scraped
);

