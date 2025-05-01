package lapdb

import (
	"database/sql"
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"

	"github.com/frioux/lap-open-wire-db/internal/lapscrape"
)

func configureDB(db *sql.DB) {
	db.Exec("PRAGMA journal_mode = WAL")
	db.Exec("PRAGMA synchronous = NORMAL")
	db.Exec("PRAGMA cache_size = 1000000000")
	db.Exec("PRAGMA foreign_keys = true")
	db.Exec("PRAGMA busy_timeout = 5000")
}

// DB implements the lapscrape.IndexStorage
type DB struct {
	db *sql.DB
}

// NewDB creates a new DB instance with the given connection settings
func NewDB(maxConns int) (*DB, error) {
	db, err := sql.Open("sqlite3", "file:db.db?cache=shared&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	configureDB(db)
	db.SetMaxOpenConns(maxConns)
	return &DB{db: db}, nil
}

func ReadDB() *DB {
	maxConns := 4
	if runtime.NumCPU() > 4 {
		maxConns = runtime.NumCPU()
	}
	db, err := NewDB(maxConns)
	if err != nil {
		panic(err)
	}
	return db
}

func WriteDB() *DB {
	db, err := NewDB(1)
	if err != nil {
		panic(err)
	}
	return db
}

// stripAnchor removes any anchor part from a URL
func stripAnchor(url string) string {
	if i := strings.Index(url, "#"); i != -1 {
		return url[:i]
	}
	return url
}

// ShouldScrapeURL implements lapscrape.IndexStorage.ShouldScrapeURL
func (d *DB) ShouldScrapeURL(url string) (bool, error) {
	// Extract date from URL format: https://blog.lostartpress.com/2024/03/30/lap-open-wire-march-30-2024/
	parts := strings.Split(url, "/")
	if len(parts) < 7 {
		return false, fmt.Errorf("invalid URL format: %s", url)
	}
	dateStr := fmt.Sprintf("%s-%s-%s", parts[3], parts[4], parts[5])
	postDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return false, err
	}

	oneWeekAgo := time.Now().AddDate(0, 0, -7)
	if postDate.After(oneWeekAgo) {
		// If less than a week old, always scrape
		return true, nil
	}

	// For older posts, only scrape if not in DB
	var count int
	baseURL := stripAnchor(url)
	err = d.db.QueryRow("SELECT COUNT(*) FROM fts_comments WHERE url LIKE ?", baseURL+"%").Scan(&count)
	if err != nil {
		return false, err
	}
	return count == 0, nil
}

// StoreContent implements lapscrape.IndexStorage.StoreContent
func (d *DB) StoreContent(comments []lapscrape.Comment) error {
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Commit()

	// First delete any existing comments with these URLs
	urls := make(map[string]struct{})
	for _, c := range comments {
		urls[stripAnchor(c.URL)] = struct{}{}
	}
	deleteStmt, err := tx.Prepare("DELETE FROM fts_comments WHERE url LIKE ?")
	if err != nil {
		return err
	}
	defer deleteStmt.Close()

	for url := range urls {
		_, err = deleteStmt.Exec(url + "%")
		if err != nil {
			return err
		}
	}

	// Then insert the new comments
	fcStmt, err := tx.Prepare("INSERT INTO fts_comments (author, time, url, inreplytourl, content) VALUES (?, ?, ?, ?, ?)")
	if err != nil {
		return err
	}
	defer fcStmt.Close()

	for _, c := range comments {
		_, err = fcStmt.Exec(c.Author, c.Time, c.URL, c.InReplyToURL, c.Content)
		if err != nil {
			return err
		}
	}

	fmt.Println("inserted", len(comments), "comments")
	return nil
}

func LoadDB(skipPagination bool) error {
	db, err := NewDB(4)
	if err != nil {
		return err
	}

	return lapscrape.ScrapeOpenWireComments(db, skipPagination)
}

// SQLX returns a sqlx.DB handle for use with the web interface
func (d *DB) SQLX() *sqlx.DB {
	return sqlx.NewDb(d.db, "sqlite3")
}
