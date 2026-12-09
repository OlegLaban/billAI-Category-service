package server

import (
	"context"
	"fmt"
	"net/http"

	logger "github.com/clhupep/simple-logger"
)

type Server struct {
	server *http.Server
	logger *logger.Logger
}

func NewServer(port string, handler http.Handler, l *logger.Logger) *Server {
	return &Server{
		server: &http.Server{
			Addr:    ":" + port,
			Handler: handler,
		},
		logger: l,
	}
}

func (s *Server) Start() error {
	s.logger.Info("Server running on port: %v", s.server.Addr)
	if err := s.server.ListenAndServe(); err != nil {
		return fmt.Errorf("server failed: %w", err)
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func (s *Server) Close() error {
	return s.server.Close()
}
