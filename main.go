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
	flag.BoolVar(&load, "load", false, "populate the database")
	flag.Parse()

	if load {
		if err := lapdb.LoadDB(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	fmt.Println("listening on :8080")
	lapweb.Web()
}
