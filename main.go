package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/frioux/lap-open-wire-db/internal/lapdb"
	"github.com/frioux/lap-open-wire-db/internal/lapweb"
)

func main() {
	var load, skipPagination bool
	flag.BoolVar(&load, "load", false, "populate the database")
	flag.BoolVar(&skipPagination, "skip-pagination", false, "Skip scraping pagination links (for testing)")
	flag.Parse()

	if load {
		if err := lapdb.LoadDB(skipPagination); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	fmt.Println("listening on :8080")
	lapweb.Web()
}
