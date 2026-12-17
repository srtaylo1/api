package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

var HealthCheckList = map[int]string{
	1: "testing health test 1",
	2: "testing health test 2",
	3: "testing health test 3",
	4: "testing health test 4",
	5: "testing health test 5",
}

func (app *application) healthcheckHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "status: available\nenv: %s\nversion: %s\n", app.config.env, version)
}

func (app *application) healthcheckByIDHandler(w http.ResponseWriter, r *http.Request) {
	params := httprouter.ParamsFromContext(r.Context())

	id, err := strconv.Atoi(params.ByName("id"))
	if err != nil || id < 1 {
		app.genericErrorHandler(w, http.StatusBadRequest, "Input is NaN")
		return
	}
	healthcheck, ok := HealthCheckList[id]
	if !ok {
		app.genericErrorHandler(w, http.StatusNotFound, "Wasn't able to find healthcheck entry")
		return
	}
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Diagnostic check for id: %d, resource: %s", id, healthcheck)
}
