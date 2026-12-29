package main

import (
	"log"
	"os"

	"github.com/vibed-coded/go-template/migrations"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "up" {
		log.Fatal("usage: migrate up")
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL is required")
	}
	if err := migrations.Up(url); err != nil {
		log.Fatal(err)
	}
	log.Print("Database migrations applied")
}
