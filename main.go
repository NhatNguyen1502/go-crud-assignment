package main

import (
	"log"

	"go-crud-assignment/config"
	"go-crud-assignment/internal/app"
	"go-crud-assignment/internal/infrastructure"
)

func main() {
	cfg := config.Load()

	db := infrastructure.NewDBConnection(cfg)
	defer db.Close()

	a := app.NewApp(db)

	log.Printf("server starting on port %s", cfg.ServerPort)
	if err := a.Run(cfg.ServerPort); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
