package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type API struct {
	config APIConfig
}

// mount

func (app *API) mount() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	http.ListenAndServe(":3333", r)
	return r
}

type APIConfig struct {
	address string //8080
	db      dbConfig
}

// run
type dbConfig struct {
	dsn string //data source name
}
