// Command vr2_api_example demonstrates OAuth2 and the VerticalResponse API.
package main

import (
	"errors"
	"log"
	"net/http"
	"time"
)

func main() {
	cfg := loadConfig()

	srv := &server{
		cfg:    cfg,
		store:  newStore(secureCookies(cfg.Redirect)),
		client: newClient(),
	}
	go srv.store.janitor(sweepInterval)

	log.Printf("api          %s", cfg.API)
	log.Printf("auth         %s", cfg.Auth)
	log.Printf("redirect uri %s", cfg.Redirect)
	log.Printf("listening on %s", cfg.Addr)

	listener := &http.Server{
		Addr:              cfg.Addr,
		Handler:           srv.routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := listener.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
