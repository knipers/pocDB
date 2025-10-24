package main

import (
	"context"
	"log"
	"pocDB/internal/infra/database"
)

func main() {
	db, err := database.NewDB()
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}

	repository := database.NewExemploRepository(db)

	repository.GetExemplo(context.Background())
}
