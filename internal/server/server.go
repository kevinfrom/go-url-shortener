package server

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/kevinfrom/go-url-shortener/internal/config"
	"github.com/kevinfrom/go-url-shortener/internal/server/handlers"
)

type Server struct {
	address string
}

func NewServer(c *config.Config, logger *slog.Logger) *Server {
	logger.Debug("registering handlers")
	http.HandleFunc("/health", handlers.HealthHandler)
	http.HandleFunc("/redirects", handlers.RedirectsHandler)
	http.HandleFunc("/{short_code}", handlers.ShortUrlHandler)

	return &Server{
		address: fmt.Sprintf(":%d", c.Port()),
	}
}

func (s *Server) Start() error {
	return http.ListenAndServe(s.address, nil)
}
