package lapweb

import (
	"embed"
	"html/template"
	"net"
	"net/http"
	"os"

	"github.com/frioux/lap-open-wire-db/internal/lapdb"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

func Web() {
	db := sqlx.NewDb(lapdb.ReadDB(), "sqlite3")

	mux := http.NewServeMux()
	mux.Handle("/", search(db))
	mux.Handle("/favicon.ico", emoji('🪚'))
	mux.Handle("/static/", cacheControlHandler(http.FileServer(http.FS(staticFS))))
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("User-agent: *\nAllow: /\n"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	l, err := net.Listen("tcp", ":"+port)
	if err != nil {
		panic(err)
	}

	http.Serve(l, mux)
}

//go:embed tpl/*
var templates embed.FS

//go:embed static/*
var staticFS embed.FS

var tpls *template.Template

func init() {
	var err error
	tpls, err = template.ParseFS(templates, "tpl/*")
	if err != nil {
		panic(err)
	}
}

func cacheControlHandler(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000") // Cache for 1 year
		h.ServeHTTP(w, r)
	})
}
