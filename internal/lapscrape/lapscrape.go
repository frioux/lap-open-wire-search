// Package lapscrape fetches Open Wire comments using the WordPress.com REST
// API: https://developer.wordpress.com/docs/api/
//
// The blog's own HTML is behind a Cloudflare challenge; this API is not.
package lapscrape

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Comment is a single comment as stored in the database.
type Comment struct {
	Author, Time, URL, InReplyToURL, Content string
}

const (
	siteURL   = "https://public-api.wordpress.com/rest/v1.1/sites/248094318" // blog.lostartpress.com
	userAgent = "lap-open-wire-search/1.0"

	// perPage is the API's maximum for the number parameter.
	perPage = 100
	// overlap is how many items consecutive pages share. The API orders by
	// date alone, so items with equal dates can trade places between requests;
	// without overlap, one straddling a page boundary can be missed.
	overlap = 10

	// pause spaces out requests, since the API answers bursts with 429s.
	pause = 2 * time.Second

	// maxRetries bounds how many times a transient failure (network error,
	// 429 or 5xx) is retried before the whole load fails.
	maxRetries = 5
)

// emails matches addresses, which the blog hides from scrapers but the API
// doesn't. They're replaced with what the blog serves, since the database is
// published.
var emails = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,}`)

const redacted = "[email\u00a0protected]"

type client struct {
	base    string
	pause   time.Duration // before each request
	backoff time.Duration // grows linearly with each retry
	http    http.Client
}

type post struct {
	ID  int    `json:"ID"`
	URL string `json:"URL"`
}

type apiComment struct {
	ID     int    `json:"ID"`
	URL    string `json:"URL"`
	Date   string `json:"date"` // RFC 3339, in the blog's time zone
	Author struct {
		Name string `json:"name"`
	} `json:"author"`
	Content string `json:"content"` // rendered HTML
	// Parent is false for top-level comments and an object for replies.
	Parent json.RawMessage `json:"parent"`
}

// ScrapeOpenWireComments calls fn with the comments of each Open Wire post,
// oldest first. It stops at the first error, whether from the API or from fn.
func ScrapeOpenWireComments(fn func([]Comment) error) error {
	c := &client{base: siteURL, pause: pause, backoff: 5 * time.Second, http: http.Client{Timeout: time.Minute}}
	return c.scrape(fn)
}

func (c *client) scrape(fn func([]Comment) error) error {
	// https://developer.wordpress.com/docs/api/1.1/get/sites/%24site/posts/
	posts, err := fetchAll(c, "/posts/", url.Values{
		"category": {"open-wire"},
		"fields":   {"ID,URL"},
	}, "posts", func(p post) int { return p.ID })
	if err != nil {
		return fmt.Errorf("listing Open Wire posts: %w", err)
	}

	for _, p := range posts {
		// https://developer.wordpress.com/docs/api/1.1/get/sites/%24site/posts/%24post_ID/replies/
		raw, err := fetchAll(c, "/posts/"+strconv.Itoa(p.ID)+"/replies/", url.Values{
			"type":   {"comment"}, // no pingbacks or trackbacks
			"fields": {"ID,URL,date,author,content,parent"},
		}, "comments", func(c apiComment) int { return c.ID })
		if err != nil {
			return fmt.Errorf("fetching comments for %s: %w", p.URL, err)
		}
		cs, err := comments(p, raw)
		if err != nil {
			return fmt.Errorf("converting comments for %s: %w", p.URL, err)
		}
		if err := fn(cs); err != nil {
			return fmt.Errorf("processing comments for %s: %w", p.URL, err)
		}
	}
	return nil
}

// fetchAll reads every item of a list endpoint, oldest first so that items
// added while paging land at the end. The items are under key in each response.
// It fails if it ends up with fewer distinct items than the API says exist.
func fetchAll[T any](c *client, path string, q url.Values, key string, id func(T) int) ([]T, error) {
	q.Set("order", "ASC")
	q.Set("number", strconv.Itoa(perPage))

	var all []T
	seen := map[int]bool{}
	for offset := 0; ; offset += perPage - overlap {
		q.Set("offset", strconv.Itoa(offset))

		var res map[string]json.RawMessage
		if err := c.get(c.base+path+"?"+q.Encode(), &res); err != nil {
			return nil, err
		}
		var found int
		if err := json.Unmarshal(res["found"], &found); err != nil {
			return nil, fmt.Errorf("decoding found from %s: %w", path, err)
		}
		var items []T
		if err := json.Unmarshal(res[key], &items); err != nil {
			return nil, fmt.Errorf("decoding %s from %s: %w", key, path, err)
		}

		for _, item := range items {
			if !seen[id(item)] {
				seen[id(item)] = true
				all = append(all, item)
			}
		}

		if offset+perPage >= found {
			if len(all) < found {
				return nil, fmt.Errorf("%s: got %d of %d %s", path, len(all), found, key)
			}
			return all, nil
		}
	}
}

// get decodes the JSON at u into v, retrying transient failures.
func (c *client) get(u string, v any) error {
	for attempt := 0; ; attempt++ {
		time.Sleep(c.pause)
		fmt.Fprintf(os.Stderr, " -- [%s] %s\n", time.Now().Format(time.RFC3339Nano), u)
		body, transient, err := c.try(u)
		if err == nil {
			if err := json.Unmarshal(body, v); err != nil {
				return fmt.Errorf("decoding %s: %w", u, err)
			}
			return nil
		}
		if !transient || attempt == maxRetries {
			return fmt.Errorf("GET %s: %w", u, err)
		}
		wait := time.Duration(attempt+1) * c.backoff
		fmt.Fprintf(os.Stderr, " -- retry %d/%d in %s: %v\n", attempt+1, maxRetries, wait, err)
		time.Sleep(wait)
	}
}

// try makes one request, reporting whether a failure is worth retrying.
func (c *client) try(u string) (body []byte, transient bool, err error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", userAgent)

	res, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		transient = res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500
		return nil, transient, fmt.Errorf("unexpected status %s", res.Status)
	}
	body, err = io.ReadAll(res.Body)
	return body, true, err
}

// comments converts a post's comments to their database form. A reply points at
// its parent; a top-level comment, or one whose parent isn't public, points at
// the post. Each comment's content is followed by that of the replies beneath
// it, so that a search also finds a comment by what was said in answer to it.
func comments(p post, raw []apiComment) ([]Comment, error) {
	index := map[int]int{}
	for i, r := range raw {
		index[r.ID] = i
	}

	ret := make([]Comment, 0, len(raw))
	replies := map[int][]int{} // by index, oldest first
	for i, r := range raw {
		inReplyTo := p.URL
		if s := string(r.Parent); s != "false" && s != "" {
			var parent struct {
				ID int `json:"ID"`
			}
			if err := json.Unmarshal(r.Parent, &parent); err != nil {
				return nil, fmt.Errorf("decoding parent of %s: %w", r.URL, err)
			}
			if pi, ok := index[parent.ID]; ok {
				inReplyTo = raw[pi].URL
				replies[pi] = append(replies[pi], i)
			}
		}
		content, err := text(r.Content)
		if err != nil {
			return nil, fmt.Errorf("parsing content of %s: %w", r.URL, err)
		}
		// The default name and "says:" suffix are what the blog's pages show.
		author := strings.TrimSpace(html.UnescapeString(r.Author.Name))
		if author == "" {
			author = "Anonymous"
		}
		ret = append(ret, Comment{
			Author:       emails.ReplaceAllLiteralString(author, redacted) + " says:",
			Time:         r.Date,
			URL:          r.URL,
			InReplyToURL: inReplyTo,
			Content:      emails.ReplaceAllLiteralString(content, redacted),
		})
	}

	var thread func(i int) string
	thread = func(i int) string {
		s := ret[i].Content
		for _, reply := range replies[i] {
			s += "\n\n" + thread(reply)
		}
		return s
	}
	threads := make([]string, len(ret))
	for i := range ret {
		threads[i] = thread(i)
	}
	for i := range ret {
		ret[i].Content = threads[i]
	}
	return ret, nil
}

// text returns the plain text of an HTML fragment. The source's own newlines
// separate paragraphs; one is added where a line break has none.
func text(fragment string) (string, error) {
	nodes, err := html.ParseFragment(strings.NewReader(fragment), &html.Node{
		Type:     html.ElementNode,
		Data:     "div",
		DataAtom: atom.Div,
	})
	if err != nil {
		return "", err
	}

	var b strings.Builder
	breakPending := false
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			if breakPending && !strings.HasPrefix(n.Data, "\n") {
				b.WriteByte('\n')
			}
			breakPending = false
			b.WriteString(n.Data)
			return
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
		switch n.DataAtom {
		case atom.Br, atom.P, atom.Li, atom.Blockquote, atom.Div, atom.Pre:
			breakPending = true
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return strings.TrimSpace(b.String()), nil
}
