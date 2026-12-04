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

	logger := logging.NewLogger(config)

	logger.Debug("starting server")
	server := server.NewServer(config)
	log.Fatal(server.Start())
}
