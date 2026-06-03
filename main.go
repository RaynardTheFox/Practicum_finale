package main

import (
	"log"
	"os"

	"finale-projecte/pkg/db"
	"finale-projecte/pkg/server"
)

func main() {
	dbFile := "scheduler.db"
	if envFile := os.Getenv("TODO_DBFILE"); envFile != "" {
		dbFile = envFile
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("close db: %v", err)
		}
	}()

	if err := server.Start(); err != nil {
		log.Fatal(err)
	}
}
