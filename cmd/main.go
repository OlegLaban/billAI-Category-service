package main

import (
	"log"

	"github.com/OlegLaban/billAI-Category-service/internal/app"
	"github.com/OlegLaban/billAI-Category-service/internal/config"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	app.Run(cfg)
}
