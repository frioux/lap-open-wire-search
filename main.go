package main

import (
	"flag"
	"fmt"

	"github.com/frioux/lap-open-wire-db/internal/lapdb"
	"github.com/frioux/lap-open-wire-db/internal/lapweb"
)

func main() {
	var load bool
	flag.BoolVar(&load, "load", false, "populate the database")
	flag.Parse()

	if load {
		lapdb.LoadDB()
		return
	}

	fmt.Println("listening on :8080")
	lapweb.Web()
}
