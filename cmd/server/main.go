package main

import (
	"go-web-scaffold/internal/app"
	"log"
)

func main() {
	application, err := app.New()
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}

	if err := application.Run(); err != nil {
		log.Fatalf("Application exited with error: %v", err)
	}
}
