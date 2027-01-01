// Command redirect sends every request for the old Fly.io site to the static
// site on GitHub Pages, keeping the query string so old search links work.
package main

import (
	"log"
	"net/http"
	"os"
)

const target = "https://frioux.github.io/lap-open-wire-search/"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(http.ListenAndServe(":"+port, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := target
		if r.URL.RawQuery != "" {
			u += "?" + r.URL.RawQuery
		}
		// Browsers cache the redirect for a year, so repeat visitors skip Fly entirely.
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.Redirect(w, r, u, http.StatusMovedPermanently)
	})))
}
