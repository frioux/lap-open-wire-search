package lapweb

import (
	"database/sql"
	"fmt"
	"html"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/frioux/lap-open-wire-db/internal/lapdb"
)

const hlStart = "{{{HLSTART}}}"
const hlEnd = "{{{HLEND}}}"

func search(db *sqlx.DB) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		c := &searchCtx{
			db:       db,
			term:     r.URL.Query().Get("q"),
			advanced: r.URL.Query().Get("advanced") == "on",
		}
		tpl := "search.html"
		if c.Term() == "" {
			tpl = "index.html"
		}

		if c.Term() != "" {
			matches, err := c.queryMatches()
			if err != nil {
				log.Printf("search error for %q: %s", c.term, err)
				http.Error(rw, "Search error. Please try a different query.", http.StatusInternalServerError)
				return
			}
			c.matches = matches
		}

		err := tpls.ExecuteTemplate(rw, tpl, c)
		if err != nil {
			log.Printf("template error: %s", err)
		}
	})
}

type Comment struct {
	Author, Time, URL, InReplyToURL, Content string
}

func (c *Comment) HTMLContent() template.HTML {
	escaped := html.EscapeString(c.Content)
	escaped = strings.ReplaceAll(escaped, hlStart, "<b>")
	escaped = strings.ReplaceAll(escaped, hlEnd, "</b>")
	return template.HTML(escaped)
}

type searchCtx struct {
	db       *sqlx.DB
	term     string
	advanced bool
	matches  []Comment
}

func (c *searchCtx) LastComment() (template.HTML, error) {
	// MAX(time) is NULL when the table is empty (e.g. a scrape that got
	// blocked and produced an empty database). Use NullString and degrade
	// gracefully so an empty DB doesn't 500 every page via the footer.
	var lastTime sql.NullString
	err := c.db.Get(&lastTime, "SELECT MAX(time) as lasttime FROM fts_comments")
	if err != nil {
		return template.HTML(""), err
	}
	if !lastTime.Valid || lastTime.String == "" {
		return template.HTML("unknown"), nil
	}
	t, err := time.Parse(time.RFC3339, lastTime.String)
	if err != nil {
		// An unparseable timestamp shouldn't take down the whole page.
		return template.HTML(html.EscapeString(lastTime.String)), nil
	}
	return template.HTML(
		fmt.Sprintf("<time datetime='%s'>%s</time> (%s ago)",
			html.EscapeString(lastTime.String),
			html.EscapeString(t.Format(time.RFC1123)),
			time.Since(t).Truncate(time.Minute),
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

func (c *searchCtx) Matches() []Comment {
	return c.matches
}

func (c *searchCtx) queryMatches() ([]Comment, error) {
	ret := []Comment{}
	term := c.term
	if !c.advanced {
		term = lapdb.ScrubMatch(term)
	}
	if term == "" {
		return ret, nil
	}
	fmt.Println("searching for", term)

	err := c.db.Select(&ret, "SELECT author, time, url, inreplytourl, highlight(fts_comments, 4, '"+hlStart+"', '"+hlEnd+"') as content from fts_comments(?) ORDER BY rank", term)
	if err != nil {
		return nil, err
	}

	return ret, nil
}
