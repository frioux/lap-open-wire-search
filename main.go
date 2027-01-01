// Command lap-open-wire-db loads Open Wire comments into db.db, which the
// static site (see site/ and maint/build-site.sh) ships to the browser.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/frioux/lap-open-wire-db/internal/lapdb"
)

func main() {
	var load bool
	var minComments int
	flag.BoolVar(&load, "load", false, "populate the database")
	flag.IntVar(&minComments, "min-comments", 1000, "minimum comments for a load to be considered successful; guards against deploying an empty/partial DB when loading fails")
	flag.Parse()

	if !load {
		fmt.Fprintln(os.Stderr, "nothing to do: pass -load to populate db.db")
		os.Exit(2)
	}
	if err := lapdb.LoadDB(minComments); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
