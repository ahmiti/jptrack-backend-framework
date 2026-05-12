package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jptrack/backend-framework/internal/platform/container"
	"github.com/rs/zerolog/log"
)

// Server représente le serveur HTTP.
type Server struct {
	httpServer *http.Server
}

// New crée une nouvelle instance du serveur HTTP.
func New(ctn *container.Container) *Server {
	router := ctn.Router

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", ctn.Config.App.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(ctn.Config.HTTP.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(ctn.Config.HTTP.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(ctn.Config.HTTP.IdleTimeout) * time.Second,
	}

	return &Server{
		httpServer: srv,
	}
}

// Start démarre le serveur HTTP.
func (s *Server) Start() error {
	log.Info().
		Str("addr", s.httpServer.Addr).
		Msg("Serveur HTTP en écoute")

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("erreur du serveur HTTP: %w", err)
	}

	return nil
}

// Shutdown arrête le serveur HTTP proprement.
func (s *Server) Shutdown() error {
	log.Info().Msg("Arrêt du serveur HTTP...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("erreur lors de l'arrêt du serveur: %w", err)
	}

	log.Info().Msg("Serveur HTTP arrêté")
	return nil
}