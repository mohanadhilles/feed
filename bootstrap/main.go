package main

import (
	"feed/api"
	"log"
	"net/http"
	"time"
)

func (app *application) run() error {
	router := api.LoadRouter(app.store)

	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      router,
		WriteTimeout: 10 * time.Second,
		ReadTimeout:  10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	log.Printf("Starting server on %s", app.config.addr)
	return srv.ListenAndServe()
}

func main() {
	app := bootstrap()
	log.Fatal(app.run())
}
