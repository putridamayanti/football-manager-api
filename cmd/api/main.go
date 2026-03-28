package main

import (
	"football-team-manager/internal/configs"
	"football-team-manager/internal/router"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if os.Getenv("ENVIRONMENT") != "production" {
		err := godotenv.Load()
		if err != nil {
			log.Fatal("Error loading ..env file")
		}
	}

	cfg := configs.Load()

	configs.Connect(cfg.DatabaseUrl)

	r := router.Setup()

	r.Static("/uploads", "./uploads")

	log.Println("Server running on port", cfg.ServerAddress)

	err := r.Run(":" + cfg.ServerAddress)
	if err != nil {
		return
	}
}
