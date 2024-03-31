package lapscrape_test

import (
	"github.com/frioux/lap-open-wire-db/internal/lapscrape"

	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	colly "github.com/gocolly/colly/v2"
)

func TestComments(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		f, err := os.Open("./testdata/eg.html")
		if err != nil {
			panic(err)
		}
		_, err = io.Copy(w, f)
		if err != nil {
			panic(err)
		}
	}))
	defer ts.Close()

	c := colly.NewCollector()
	var cs []lapscrape.Comment
	c.OnHTML("html", func(e *colly.HTMLElement) {
		cs = lapscrape.Comments(e)
	})

	c.Visit(ts.URL)
	if len(cs) != 88 {
		t.Errorf("wrong number of comments found, expected 88, found %d\n", len(cs))
	}
}
