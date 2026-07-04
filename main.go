package main

import (
	"log"

	"go-crud-assignment/config"
	_ "go-crud-assignment/docs"
	"go-crud-assignment/internal/app"
	"go-crud-assignment/internal/infrastructure"
)

// @title           Product Management API
// @version         1.0
// @description     A simple REST API for managing products.
// @host            localhost:8080
// @BasePath        /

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
