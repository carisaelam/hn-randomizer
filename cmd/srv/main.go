package main

import (
	"log"
	"os"

	"srv.exe.dev/srv"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	server := srv.NewServer()

	log.Printf("Starting HN Randomizer server on port %s", port)
	if err := server.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}
