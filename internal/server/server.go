package server

import (
	"fmt"
	"net/http"

	"github.com/kevinfrom/go-url-shortener/internal/config"
	v1handlers "github.com/kevinfrom/go-url-shortener/internal/server/v1/handlers"
)

type Server struct {
	address string
}

func NewServer(c config.Config) *Server {
	http.HandleFunc("/api/v1/health", v1handlers.HandleHealth)

	return &Server{
		address: fmt.Sprintf(":%d", c.Port()),
	}
}

func (s *Server) Address() string {
	return s.address
}

func (s *Server) Start() error {
	return http.ListenAndServe(s.Address(), nil)
}
