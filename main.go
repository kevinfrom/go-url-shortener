package main

import (
	"log"

	"github.com/kevinfrom/go-url-shortener/internal/config"
	"github.com/kevinfrom/go-url-shortener/internal/logging"
	"github.com/kevinfrom/go-url-shortener/internal/server"
)

func main() {
	config, err := config.GetConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	err = logging.InitLogger(config)
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}

	logger, err := logging.GetLogger()
	if err != nil {
		log.Fatalf("failed to get logger: %v", err)
	}

	logger.Debug("creating server")
	server := server.NewServer(config, logger)

	logger.Info("starting server")
	log.Fatal(server.Start())
}
