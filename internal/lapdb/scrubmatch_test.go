package lapdb_test

import (
	"strconv"
	"testing"

	"github.com/frioux/lap-open-wire-db/internal/lapdb"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

type Test struct {
	in, expect string
}

var tests = []Test{
	{"No. 3", "no 3"},
	{"Bench Plane'", "bench plane"},
	{"foo AND", "foo and"},
}

func TestScrubMatch(t *testing.T) {
	for i, test := range tests {
		i, test := i, test
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			if got := lapdb.ScrubMatch(test.in); got != test.expect {
				t.Errorf("got: %q, expect: %q", got, test.expect)
			}
		})
	}
}

func setupFTSDB(t testing.TB) *sqlx.DB {
	t.Helper()
	db, err := sqlx.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("couldn't connect: %s", err)
	}
	_, err = db.Exec(`CREATE VIRTUAL TABLE fts_comments USING fts5(author, time, url, inreplytourl, content)`)
	if err != nil {
		t.Fatalf("couldn't create table: %s", err)
	}
	_, err = db.Exec(`INSERT INTO fts_comments (author, time, url, inreplytourl, content) VALUES ('test', '2024-01-01', 'http://example.com', '', 'test content')`)
	if err != nil {
		t.Fatalf("couldn't insert: %s", err)
	}
	return db
}

func TestScrubMatchReal(t *testing.T) {
	db := setupFTSDB(t)
	defer db.Close()

	for i, test := range tests {
		i, test := i, test
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			_, err := db.Exec("SELECT * FROM fts_comments(?)", lapdb.ScrubMatch(test.in))
			if err != nil {
				t.Fatalf("orig: %s, err: %s", test.in, err)
			}
		})
	}
}

func FuzzScrubMatch(f *testing.F) {
	for _, test := range tests {
		f.Add(test.in)
	}

	db := setupFTSDB(f)
	defer db.Close()

	f.Fuzz(func(t *testing.T, orig string) {
		scrubbed := lapdb.ScrubMatch(orig)
		if scrubbed == "" {
			return
		}
		_, err := db.Exec("SELECT * FROM fts_comments(?)", scrubbed)
		if err != nil {
			t.Errorf("orig: %q\nscrubbed: %q\nerr: %s", orig, scrubbed, err)
		}
	})
}
