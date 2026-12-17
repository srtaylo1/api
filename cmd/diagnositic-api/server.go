package main

import (
	"log"
	"net/http"
	"strconv"
	"time"
)

func (app *application) getServer() *http.Server {
	mux, err := app.routes()

	if err != nil {
		log.Fatal(err)
	}

	serverPtr := &http.Server{
		Addr:         ":" + strconv.Itoa(app.config.port),
		Handler:      mux,
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  10 * time.Second,
	}

	return serverPtr
}
