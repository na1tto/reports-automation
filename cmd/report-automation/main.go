package main

import (
	"log"
	"net/http"
	"time"

	"report-automation/internal/app"
)

func main() {
	application := app.New()

	server := &http.Server{
		Addr:              ":8080",
		Handler:           application.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Server started at http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
