package main

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type API struct {
	config APIConfig
}

// mount

func (app *API) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID) // rate limiting, authentication, etc.
	r.Use(middleware.RealIP)    // get the real IP address of the client
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(middleware.Timeout(60 * time.Second)) // set a timeout for all requests

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("it's health"))
	})

	// http.ListenAndServe(":3333", r)
	return r
}

// run

type APIConfig struct {
	address string //8080
	db      dbConfig
}

// run
type dbConfig struct {
	dsn string //data source name
}
