package main

import (
	"log"

	"github.com/Amrakk/RakStage-Server/interaction_server/config"
	"github.com/Amrakk/RakStage-Server/interaction_server/internal/bootstrap"
)

func main() {
	// Configuration
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	// Run
	bootstrap.Run(cfg)
}
