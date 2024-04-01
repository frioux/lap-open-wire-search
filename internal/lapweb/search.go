package lapweb

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/jmoiron/sqlx"

	"github.com/frioux/lap-open-wire-db/internal/lapdb"
)

func search(db *sqlx.DB) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		c := &searchCtx{
			db,
			r.URL.Query().Get("q"),
			r.URL.Query().Get("advanced") == "on",
		}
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
	advanced bool
}

func (c *searchCtx) HTMLAdvanced() template.HTML {
	if c.advanced {
		return template.HTML("checked")
	}
	return template.HTML("")
}

func (c *searchCtx) Term() string { return c.term }

func (c *searchCtx) Matches() ([]Comment, error) {
	ret := []Comment{}
	if c.term == "" {
		return ret, nil
	}
	if !c.advanced {
		fmt.Println("before", c.term)
		c.term = lapdb.ScrubMatch(c.term)
		fmt.Println("after", c.term)
	}

	err := c.db.Select(&ret, "SELECT *, highlight(fts_comments, 4, '<b>', '</b>') as content from fts_comments(?) ORDER BY rank", c.term)
	if err != nil {
		return nil, err
	}

	return ret, nil
}
