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

func makeColly() *colly.Collector {
	c := colly.NewCollector()
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Delay: time.Second,
		RandomDelay: time.Second,
	})
	c.OnRequest(func(r *colly.Request) {
		fmt.Fprintf(os.Stderr, " -- [%s] %s\n", time.Now().Format(time.RFC3339Nano), r.URL.String())
	})
	c.OnError(func(r *colly.Response, err error) {
		fmt.Println("Request URL:", r.Request.URL, "failed with response:", r, "\nError:", err)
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
