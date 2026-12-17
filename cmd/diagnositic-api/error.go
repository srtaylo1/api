package main

import (
	"fmt"
	"net/http"
)

func (app *application) genericErrorHandler(w http.ResponseWriter, statusCode int, message string) {

	switch statusCode {
	case 400:
		helper400(w)
	case 404:
		helper404(w)
	case 405:
		helper405(w)
	default:
		fmt.Fprintf(w, "Error occurred when handling the response. Status code: %d, Response Message: %s", statusCode, message)
	}
}

func helper400(w http.ResponseWriter) {
	w.WriteHeader(http.StatusBadRequest)
	http.Error(w, "Bad request was provided", http.StatusBadRequest)
}

func helper404(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNotFound)
	http.Error(w, "Information not found", http.StatusNotFound)
}

func helper405(w http.ResponseWriter) {
	w.WriteHeader(http.StatusMethodNotAllowed)
	http.Error(w, "Method is not allowed", http.StatusMethodNotAllowed)
}
