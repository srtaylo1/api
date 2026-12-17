package main

import (
	"github.com/julienschmidt/httprouter"
	"net/http"
)

func (app *application) routes() (http.Handler, error) {
	router := httprouter.New()
	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.healthcheckHandler)
	router.HandlerFunc(http.MethodGet, "/v1/info", app.infoHandler)
	router.HandlerFunc(http.MethodGet, "/v1/healthcheck/check/:id", app.healthcheckByIDHandler)
	return router, nil
}
