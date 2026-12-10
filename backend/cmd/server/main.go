package main

import (
	"log"

	"cv-landing-page-backend/internal/app"
	"cv-landing-page-backend/internal/config"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")

	cfg := config.Load()
	fiberApp := app.New(cfg)

	log.Printf("Go Fiber backend listening on :%s", cfg.Port)
	if err := fiberApp.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
