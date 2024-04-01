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

var tpls *template.Template

func init() {
	var err error
	tpls, err = template.ParseFS(templates, "tpl/*")
	if err != nil {
		panic(err)
	}
}
