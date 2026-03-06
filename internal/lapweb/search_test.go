package lapweb

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) *sqlx.DB {
	t.Helper()
	db, err := sqlx.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("couldn't connect: %s", err)
	}
	_, err = db.Exec(`CREATE VIRTUAL TABLE fts_comments USING fts5(author, time, url, inreplytourl, content, hidden, content_type)`)
	if err != nil {
		t.Fatalf("couldn't create table: %s", err)
	}
	_, err = db.Exec(`INSERT INTO fts_comments (author, time, url, inreplytourl, content, hidden, content_type) VALUES ('Bob', '2024-01-01T00:00:00Z', 'http://example.com/1', '', 'I love hand planes', '', 'comment')`)
	if err != nil {
		t.Fatalf("couldn't insert: %s", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestQueryMatches(t *testing.T) {
	db := setupTestDB(t)
	c := &searchCtx{db: db, term: "hand"}

	matches, err := c.queryMatches()
	if err != nil {
		t.Fatalf("queryMatches returned error: %s", err)
	}
	if len(matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(matches))
	}
	if matches[0].Author != "Bob" {
		t.Errorf("expected author Bob, got %q", matches[0].Author)
	}
}

func TestHTMLContentEscapesXSS(t *testing.T) {
	c := &Comment{Content: hlStart + "<script>alert('xss')</script>" + hlEnd}
	got := string(c.HTMLContent())
	want := "<b>&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;</b>"
	if got != want {
		t.Errorf("got:  %s\nwant: %s", got, want)
	}
}

func TestSearchHandler(t *testing.T) {
	db := setupTestDB(t)
	handler := search(db)

	req := httptest.NewRequest("GET", "/?q=hand", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if !strings.Contains(body, "<b>hand</b>") {
		t.Errorf("expected highlighted 'hand' in body, got:\n%s", body)
	}
}
