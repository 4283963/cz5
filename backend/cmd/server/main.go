package main

import (
	"log"

	"grain-dryer-backend/internal/config"
	"grain-dryer-backend/internal/database"
	"grain-dryer-backend/internal/router"
)

func main() {
	cfg := config.Load()

	database.Init(cfg)
	defer database.Close()

	r := router.Setup()

	log.Printf("Server starting on port %s...", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
