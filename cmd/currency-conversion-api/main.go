package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

func main(){
	port := flag.String("p", "8080", "Configure the port the server will run on")

	flag.Parse()
	mux:= http.NewServeMux()
	mux.HandleFunc("GET /api/v1/convert/", func (w http.ResponseWriter, r *http.Request){
		from := r.URL.Query().Get("from")
		to := r.URL.Query().Get("to")
		amount, err := strconv.Atoi(r.URL.Query().Get("amount"))
		if err != nil{
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, "Registering... from: %s, to: %s, amount: %d", from, to, amount)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Welcome...")
	})
	server := &http.Server{
		Addr: ":" + *port,
		Handler: mux,
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout: 10 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}