package lapweb

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/jmoiron/sqlx"
)

func search(db *sqlx.DB) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		c := &searchCtx{db, r.URL.Query().Get("q")}
		fmt.Println("searching for", c.Term())
		tpl := "search.html"
		if c.Term() == "" {
			tpl = "index.html"
		}

		err := tpls.ExecuteTemplate(rw, tpl, c)
		if err != nil {
			panic(err)
		}
	})
}

type Comment struct {
	Author, Time, URL, InReplyToURL, Content string
}

func (c *Comment) HTMLContent() template.HTML {
	return template.HTML(c.Content)
}

type searchCtx struct {
	db   *sqlx.DB
	term string
}

func (c *searchCtx) Term() string { return c.term }

func (c *searchCtx) Matches() ([]Comment, error) {
	ret := []Comment{}
	if c.term == "" {
		return ret, nil
	}
	err := c.db.Select(&ret, "SELECT *, highlight(fts_comments, 4, '<b>', '</b>') as content from fts_comments(?) ORDER BY rank", c.term)
	if err != nil {
		return nil, err
	}

	return ret, nil
}
