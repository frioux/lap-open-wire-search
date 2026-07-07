package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/frioux/lap-open-wire-db/internal/lapdb"
	"github.com/frioux/lap-open-wire-db/internal/lapweb"
)

func main() {
	var load bool
	var minComments int
	flag.BoolVar(&load, "load", false, "populate the database")
	flag.IntVar(&minComments, "min-comments", 1000, "minimum comments for a load to be considered successful; guards against deploying an empty/partial DB when scraping is blocked")
	flag.Parse()

	if load {
		if err := lapdb.LoadDB(minComments); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	fmt.Println("listening on :8080")
	lapweb.Web()
}
