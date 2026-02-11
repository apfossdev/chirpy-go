package main

import (
	"net/http"
	"log"
)

func main() {
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir(".assets/logo.png")))
	fileServer := http.FileServer(http.Dir("./assets"))
	mux.Handle("/assets", http.StripPrefix("/assets/", fileServer))

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Fatal(server.ListenAndServe())
}
