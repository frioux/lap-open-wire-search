package lapdb

import (
	"fmt"
	"database/sql"

	_ "github.com/mattn/go-sqlite3"

	"github.com/frioux/lap-open-wire-db/internal/lapscrape"
)

func LoadDB() {
	db, err := sql.Open("sqlite3", "file:db.db?cache=shared")
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(1)
	

	lapscrape.ScrapeOpenWireComments(func (cs []lapscrape.Comment) bool {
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
