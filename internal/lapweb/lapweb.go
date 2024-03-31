package lapweb

import (
	"net/http"
	"net"
	"embed"
	"html/template"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)


func Web() {
	db, err := sqlx.Open("sqlite3", "file:db.db?cache=shared")
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(1)

	mux := http.NewServeMux()
	mux.Handle("/", search(db))

	l, err := net.Listen("tcp", ":8080")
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
