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
	db, err := sql.Open("sqlite3", "file:db.db?cache=shared?_txlock=immediate")
	if err != nil {
		panic(err)
	}
	configureDB(db)
	db.SetMaxOpenConns(1)

	return db
}

func LoadDB() {
	db := WriteDB()

	lapscrape.ScrapeOpenWireComments(func(cs []lapscrape.Comment) bool {
		tx, err := db.Begin()
		if err != nil {
			fmt.Println(err)
			return true
		}
		defer tx.Commit()

		rcStmt, err := tx.Prepare("INSERT INTO raw_comments (author, time, url, inreplytourl, content) VALUES (?, ?, ?, ?, ?)")
		if err != nil {
			fmt.Println(err)
			return true
		}
		defer rcStmt.Close()

		fcStmt, err := tx.Prepare("INSERT INTO fts_comments (author, time, url, inreplytourl, content) VALUES (?, ?, ?, ?, ?)")
		if err != nil {
			fmt.Println(err)
			return true
		}
		defer fcStmt.Close()

		for _, c := range cs {
			_, err = rcStmt.Exec(c.Author, c.Time, c.URL, c.InReplyToURL, c.Content)
			if err != nil {
				fmt.Println(err)
				return true
			}
			_, err = fcStmt.Exec(c.Author, c.Time, c.URL, c.InReplyToURL, c.Content)
			if err != nil {
				fmt.Println(err)
				return true
			}
		}

		fmt.Println("inserted", len(cs), "comments")
		return false
	})
}
