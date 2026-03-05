package lapweb

import (
	"fmt"
	"html/template"
	"net/http"
	"time"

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

func (c *searchCtx) LastComment() (template.HTML, error) {
	var in struct { LastTime string }
	err := c.db.Get(&in, "SELECT MAX(time) as lasttime FROM fts_comments")
	if err != nil {
		return template.HTML(""), err
	}
	t, err := time.Parse(time.RFC3339, in.LastTime)
	if err != nil {
		return template.HTML(""), err
	}
	return template.HTML(
		fmt.Sprintf("<time datetime='%s'>%s</time> (%s ago)",
			in.LastTime,
			t.Format(time.RFC1123),
			time.Now().Sub(t).Truncate(time.Minute),
		),
	), nil
}



func (c *searchCtx) HTMLAdvanced() template.HTMLAttr {
	if c.advanced {
		return template.HTMLAttr("checked")
	}
	return template.HTMLAttr("")
}

func (c *searchCtx) Term() string { return c.term }

func (c *searchCtx) Matches() ([]Comment, error) {
	ret := []Comment{}
	term := c.term
	if !c.advanced {
		term = lapdb.ScrubMatch(term)
	}
	if term == "" {
		return ret, nil
	}
	fmt.Println("searching for", term)

	err := c.db.Select(&ret, "SELECT *, highlight(fts_comments, 4, '<b>', '</b>') as content from fts_comments(?) ORDER BY rank", term)
	if err != nil {
		return nil, err
	}

	return ret, nil
}
