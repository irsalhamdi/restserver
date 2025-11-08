package main

import (
	"log"
	"net/http"

	"github.com/irsalhamdi/restserver/handler"
)

func main() {
	http.HandleFunc("/hello", handler.HelloHandler)

	addr := ":8080"
	log.Printf("REST server running on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
