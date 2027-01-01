package lapscrape

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const postURL = "https://example.com/open-wire/"

// serve runs a scrape against handler and returns the comments it produced.
func serve(t *testing.T, handler http.HandlerFunc) ([]Comment, error) {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	var got []Comment
	c := &client{base: ts.URL}
	err := c.scrape(func(cs []Comment) error {
		got = append(got, cs...)
		return nil
	})
	return got, err
}

// comment is one canned API comment.
func comment(id int, parent, content string) string {
	return fmt.Sprintf(`{"ID":%d,"URL":"%s#comment-%d","date":"2024-02-03T07:51:22-05:00","author":{"name":"Ann &amp; Bo"},"content":%s,"parent":%s}`,
		id, postURL, id, strconv.Quote(content), parent)
}

// api serves one post whose comments are paged like the real API.
func api(comments []string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		switch r.URL.Path {
		case "/posts/":
			fmt.Fprintf(w, `{"found":1,"posts":[{"ID":7,"URL":%q}]}`, postURL)
		case "/posts/7/replies/":
			start := min(offset, len(comments))
			end := min(start+perPage, len(comments))
			fmt.Fprintf(w, `{"found":%d,"comments":[%s]}`, len(comments), strings.Join(comments[start:end], ","))
		default:
			http.NotFound(w, r)
		}
	}
}

func TestPagination(t *testing.T) {
	var cs []string
	for i := 1; i <= 2*perPage+1; i++ {
		cs = append(cs, comment(i, "false", "<p>hi</p>"))
	}
	got, err := serve(t, api(cs))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(cs) {
		t.Fatalf("got %d comments, want %d", len(got), len(cs))
	}
	if want := postURL + "#comment-201"; got[200].URL != want {
		t.Errorf("last URL = %q, want %q", got[200].URL, want)
	}
}

// Comments with equal dates can trade places between requests.
func TestUnstableOrder(t *testing.T) {
	var cs []string
	for i := 1; i <= perPage+1; i++ {
		cs = append(cs, comment(i, "false", "hi"))
	}
	swapped := slices.Clone(cs)
	swapped[perPage-1], swapped[perPage] = swapped[perPage], swapped[perPage-1]

	first, later := api(cs), api(swapped)
	got, err := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("offset") == "0" {
			first(w, r)
			return
		}
		later(w, r)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(cs) {
		t.Errorf("got %d comments, want %d", len(got), len(cs))
	}
}

func TestPostPagination(t *testing.T) {
	var posts []string
	for i := 1; i <= perPage+1; i++ {
		posts = append(posts, fmt.Sprintf(`{"ID":%d,"URL":%q}`, i, postURL))
	}
	replies := 0
	_, err := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/posts/" {
			replies++
			fmt.Fprint(w, `{"found":0,"comments":[]}`)
			return
		}
		page := posts[:perPage]
		if offset, _ := strconv.Atoi(r.URL.Query().Get("offset")); offset > 0 {
			page = posts[offset:]
		}
		fmt.Fprintf(w, `{"found":%d,"posts":[%s]}`, len(posts), strings.Join(page, ","))
	})
	if err != nil {
		t.Fatal(err)
	}
	if replies != len(posts) {
		t.Errorf("fetched comments for %d posts, want %d", replies, len(posts))
	}
}

func TestComments(t *testing.T) {
	got, err := serve(t, api([]string{
		comment(1, "false", "<p>Is a 2&#8243; chisel &amp; mallet OK?</p>\n<p>Thanks<br />\nAl</p>\n"),
		comment(2, `{"ID":1,"type":"comment"}`, `<p>Yes, <a href="https://example.com">see this</a>.</p><p>Bye<br>now</p>`),
		comment(3, `{"ID":99,"type":"comment"}`, "<p>orphan</p>\n"),
		comment(4, `{"ID":2,"type":"comment"}`, "<p>deep</p>"),
		comment(5, `{"ID":1,"type":"comment"}`, "<p>late</p>"),
	}))
	if err != nil {
		t.Fatal(err)
	}
	const when, who = "2024-02-03T07:51:22-05:00", "Ann & Bo says:"
	want := []Comment{
		{who, when, postURL + "#comment-1", postURL, "Is a 2″ chisel & mallet OK?\nThanks\nAl\n\nYes, see this.\nBye\nnow\n\ndeep\n\nlate"},
		{who, when, postURL + "#comment-2", postURL + "#comment-1", "Yes, see this.\nBye\nnow\n\ndeep"},
		{who, when, postURL + "#comment-3", postURL, "orphan"},
		{who, when, postURL + "#comment-4", postURL + "#comment-2", "deep"},
		{who, when, postURL + "#comment-5", postURL + "#comment-1", "late"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestAnonymousAndEmails(t *testing.T) {
	c := `{"ID":1,"URL":"u","author":{"name":""},"parent":false,` +
		`"content":"<p>Write <a href=\"mailto:a.b@example.co.uk\">a.b@example.co.uk</a>.</p>"}`
	got, err := serve(t, api([]string{c}))
	if err != nil {
		t.Fatal(err)
	}
	if want := "Anonymous says:"; got[0].Author != want {
		t.Errorf("author = %q, want %q", got[0].Author, want)
	}
	if want := "Write [email\u00a0protected]."; got[0].Content != want {
		t.Errorf("content = %q, want %q", got[0].Content, want)
	}
}

func TestErrors(t *testing.T) {
	ok := api([]string{comment(1, "false", "hi")})
	// failing serves ok except that comment requests get status and body.
	failing := func(status int, body string, requests *int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/posts/" {
				ok(w, r)
				return
			}
			*requests++
			w.WriteHeader(status)
			fmt.Fprint(w, body)
		}
	}
	for _, tc := range []struct {
		name     string
		status   int
		body     string
		requests int
	}{
		{"forbidden", http.StatusForbidden, "Just a moment...", 1},
		{"server error", http.StatusBadGateway, "", 1 + maxRetries},
		{"rate limited", http.StatusTooManyRequests, "", 1 + maxRetries},
		{"not JSON", http.StatusOK, "<html>", 1},
		{"missing fields", http.StatusOK, "{}", 1},
		{"short", http.StatusOK, `{"found":2,"comments":[` + comment(1, "false", "hi") + `]}`, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			if _, err := serve(t, failing(tc.status, tc.body, &requests)); err == nil {
				t.Error("expected an error")
			}
			if requests != tc.requests {
				t.Errorf("made %d requests, want %d", requests, tc.requests)
			}
		})
	}
}

func TestRetrySucceeds(t *testing.T) {
	ok := api([]string{comment(1, "false", "hi")})
	failed := false
	got, err := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if !failed {
			failed = true
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		ok(w, r)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Errorf("got %d comments, want 1", len(got))
	}
}

func TestCallbackError(t *testing.T) {
	ts := httptest.NewServer(api(nil))
	defer ts.Close()

	want := errors.New("boom")
	c := &client{base: ts.URL}
	if err := c.scrape(func([]Comment) error { return want }); !errors.Is(err, want) {
		t.Errorf("got %v, want %v", err, want)
	}
}
