package lapscrape

import (
	"fmt"
	"os"
	"strconv"
	"time"

	colly "github.com/gocolly/colly/v2"
)

type Comment struct {
	Author, Time, URL, InReplyToURL, Content string
}

// maxRetries bounds how many times a failed request is retried before we give
// up on it. Cloudflare occasionally returns a transient 5xx (e.g. a 520) to the
// scraper; retrying with backoff usually clears it, which keeps a single blip
// from producing an empty database.
const maxRetries = 3

func makeColly() *colly.Collector {
	c := colly.NewCollector(
		// Identify ourselves honestly. The site's robots.txt sets
		// Content-Signal: search=yes, so a descriptive search-indexer UA
		// is both accurate and less likely to trip generic bot heuristics
		// than colly's default UA.
		colly.UserAgent("Mozilla/5.0 (compatible; lap-open-wire-search/1.0; +https://lap-open-wire-search.fly.dev)"),
	)
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Delay: time.Second,
		RandomDelay: time.Second,
	})
	c.OnRequest(func(r *colly.Request) {
		fmt.Fprintf(os.Stderr, " -- [%s] %s\n", time.Now().Format(time.RFC3339Nano), r.URL.String())
	})
	c.OnError(func(r *colly.Response, err error) {
		retries, _ := r.Ctx.GetAny("retries").(int)
		if retries < maxRetries {
			retries++
			r.Ctx.Put("retries", retries)
			// Linear backoff: 5s, 10s, 15s.
			wait := time.Duration(retries) * 5 * time.Second
			fmt.Fprintf(os.Stderr, " -- retry %d/%d in %s for %s: %v\n", retries, maxRetries, wait, r.Request.URL, err)
			time.Sleep(wait)
			if rerr := r.Request.Retry(); rerr != nil {
				fmt.Println("Request URL:", r.Request.URL, "could not be retried:", rerr)
			}
			return
		}
		fmt.Println("Request URL:", r.Request.URL, "failed after", maxRetries, "retries with response:", r, "\nError:", err)
	})
	return c
}

func ScrapeOpenWireComments(fn func([]Comment) bool) error {
	urls := OpenWires()
	c := makeColly()
	var fnErr error
	c.OnHTML("html", func(e *colly.HTMLElement) {
		if fnErr != nil {
			return
		}
		if fn(Comments(e)) {
			fnErr = fmt.Errorf("callback error processing %s", e.Request.URL)
		}
	})
	for _, url := range urls {
		if fnErr != nil {
			break
		}
		c.Visit(url)
	}
	return fnErr
}

func Comments(e *colly.HTMLElement) []Comment { return levelNComments(e, 1, e.Request.URL.String()) }

func levelNComments(e *colly.HTMLElement, level int, inReplyTo string) []Comment {
	e.DOM.Find("div.comment-likes").Remove()
	ret := []Comment{}
	e.ForEach("li.depth-"+strconv.Itoa(level), func(_ int, e *colly.HTMLElement) {
		c := Comment{
			Author:       e.ChildText("div.comment-author"),
			Time:         e.ChildAttr("time", "datetime"),
			URL:          e.ChildAttr("div.comment-metadata a", "href"),
			Content:      e.ChildText("div.comment-content"),
			InReplyToURL: inReplyTo,
		}
		ret = append(ret, c)
		ret = append(ret, levelNComments(e, level+1, c.URL)...)
	})
	return ret
}

func OpenWires() []string {
	urls := []string{}
	c := makeColly()

	// add actual open wire link
	c.OnHTML("header.entry-header", func(e *colly.HTMLElement) {
		urls = append(urls, e.ChildAttr("h2.entry-title a", "href"))
	})

	// enqueue the next page to visit
	c.OnHTML("ul.page-numbers", func(e *colly.HTMLElement) {
		next := e.ChildAttr("a.next", "href")
		if next == "" {
			return
		}
		c.Visit(next)
	})
	c.Visit("https://blog.lostartpress.com/category/open-wire/")

	return urls
}
