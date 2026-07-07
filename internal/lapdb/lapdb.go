package lapdb

import (
	"database/sql"
	"fmt"
	"runtime"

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

func ReadDB() *sql.DB {
	db, err := sql.Open("sqlite3", "file:db.db?cache=shared&_txlock=immediate")
	if err != nil {
		panic(err)
	}
	configureDB(db)
	if runtime.NumCPU() > 4 {
		db.SetMaxOpenConns(runtime.NumCPU())
	} else {
		db.SetMaxOpenConns(4)
	}

	return db
}

func WriteDB() *sql.DB {
	db, err := sql.Open("sqlite3", "file:db.db?cache=shared&_txlock=immediate")
	if err != nil {
		panic(err)
	}
	configureDB(db)
	db.SetMaxOpenConns(1)

	return db
}

// LoadDB scrapes Open Wire comments into the database. It returns an error if
// fewer than minComments were loaded, which guards against silently shipping an
// empty or partial database when scraping is blocked (e.g. Cloudflare returning
// an error page to a datacenter IP). Callers such as create-db.sh rely on this
// non-zero exit to abort a deploy before overwriting good production data.
func LoadDB(minComments int) error {
	db := WriteDB()
	defer db.Close()

	total := 0
	err := lapscrape.ScrapeOpenWireComments(func(cs []lapscrape.Comment) bool {
		tx, err := db.Begin()
		if err != nil {
			fmt.Println(err)
			return true
		}
		defer tx.Commit()

		fcStmt, err := tx.Prepare("INSERT INTO fts_comments (author, time, url, inreplytourl, content) VALUES (?, ?, ?, ?, ?)")
		if err != nil {
			fmt.Println(err)
			return true
		}
		defer fcStmt.Close()

		for _, c := range cs {
			_, err = fcStmt.Exec(c.Author, c.Time, c.URL, c.InReplyToURL, c.Content)
			if err != nil {
				fmt.Println(err)
				return true
			}
		}

		total += len(cs)
		fmt.Println("inserted", len(cs), "comments")
		return false
	})
	if err != nil {
		return err
	}

	if total < minComments {
		return fmt.Errorf("loaded only %d comments (minimum %d): scraping was likely blocked or failed; refusing to keep a broken database", total, minComments)
	}
	fmt.Println("loaded", total, "comments total")
	return nil
}
