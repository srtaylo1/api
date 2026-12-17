package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main(){
	port := flag.String("p", "8080", "Configure the port the server will run on")

	flag.Parse()
	mux:= http.NewServeMux()
	mux.HandleFunc("GET /api/v1/convert/", func (w http.ResponseWriter, r *http.Request){
		fmt.Fprint(w, "Registering...")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Welcome...")
	})
	server := &http.Server{
		Addr: ":" + *port,
		Handler: mux,
		ReadTimeout: 5 * time.Second,
		
	}
	log.Fatal(server.ListenAndServe())
}