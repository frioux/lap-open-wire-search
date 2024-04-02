package lapdb_test

import (
	"github.com/jmoiron/sqlx"
	"fmt"
	"strconv"
	"testing"
	"runtime"

	"github.com/frioux/lap-open-wire-db/internal/lapdb"
	_ "github.com/mattn/go-sqlite3"
)

type Test struct {
	in, expect string
}

var tests = []Test{
	{"No. 3", "no  3"},
	{"Bench Plane'", "bench plane "},
	{"foo AND", "foo and"},
}

func TestScrubMatch(t *testing.T) {
	for i, test := range tests {
		i, test := i, test
		t.Run(strconv.Itoa(i), func (t *testing.T) {
			if got := lapdb.ScrubMatch(test.in); got != test.expect {
				t.Errorf("got: %s, expect: %s", got, test.expect)
			}
		})
	}
}

func TestScrubMatchReal(t *testing.T) {
	db, err := sqlx.Open("sqlite3", "file:db2.db?cache=shared&_txlock=immediate")
	if err != nil {
		t.Errorf("coudln't connect: %s", err)
	}
	db.Exec("PRAGMA journal_mode = WAL")
	db.Exec("PRAGMA synchronous = NORMAL")
	db.Exec("PRAGMA cache_size = 1000000000")
	db.Exec("PRAGMA foreign_keys = true")
	db.Exec("PRAGMA busy_timeout = 5000")
	if runtime.NumCPU() > 4 {
		db.SetMaxOpenConns(runtime.NumCPU())
	} else {
		db.SetMaxOpenConns(4)
	}

	for i, test := range tests {
		i, test := i, test
		t.Run(strconv.Itoa(i), func (t *testing.T) {
			ret := []interface{}{}
			err := db.Select(&ret, "SELECT * FROM f(?)", lapdb.ScrubMatch(test.in))
			if err != nil {
				panic(fmt.Sprintf("orig: %s, err: %s", test.in, err))
			}
		})
	}
}

func FuzzScrubMatch(f *testing.F) {
	for _, test := range tests {
		f.Add(test.in)
	}

	db, err := sqlx.Open("sqlite3", "file:db2.db?cache=shared&_txlock=immediate")
	if err != nil {
		f.Errorf("coudln't connect: %s", err)
	}
	db.Exec("PRAGMA journal_mode = WAL")
	db.Exec("PRAGMA synchronous = NORMAL")
	db.Exec("PRAGMA cache_size = 1000000000")
	db.Exec("PRAGMA foreign_keys = true")
	db.Exec("PRAGMA busy_timeout = 5000")
	if runtime.NumCPU() > 4 {
		db.SetMaxOpenConns(runtime.NumCPU())
	} else {
		db.SetMaxOpenConns(4)
	}

	f.Fuzz(func(t *testing.T, orig string) {
		ret := []interface{}{}
		scrubbed := lapdb.ScrubMatch(orig)
		if scrubbed == "" {
			return
		}
		err := db.Select(&ret, "SELECT * FROM f(?)", scrubbed)
		if err != nil {
			t.Errorf("orig: %q\nscrubbed: %q\nerr: %s", orig, scrubbed, err)
		}
	})
}
