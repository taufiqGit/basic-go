package main

import (
	"log"
	"net/http"
)

func createServer() *http.Server {
	return &http.Server{
		Addr:    ":8080",
		Handler: http.DefaultServeMux,
	}
}

func runServer(server *http.Server) error {
	return server.ListenAndServe()
}

func main() {
	server := createServer()
	if err := runServer(server); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
