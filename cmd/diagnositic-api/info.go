package main

import (
	"fmt"
	"net/http"
)

func (app *application) infoHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "Service Name: Diagnostic API")
	fmt.Fprintln(w, "version: ", version)
}
