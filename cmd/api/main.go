package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/jptrack/backend-framework/internal/modules/reports/application"
	"github.com/jptrack/backend-framework/internal/modules/reports/infrastructure"
	"github.com/jptrack/backend-framework/internal/modules/reports/transport"
	"github.com/jptrack/backend-framework/internal/platform/config"
	"github.com/jptrack/backend-framework/internal/platform/container"
	"github.com/jptrack/backend-framework/internal/platform/logger"
	"github.com/jptrack/backend-framework/internal/platform/server"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger.Init(cfg.App.Name, cfg.Logging.Level, cfg.Logging.Format)

	log.Info().
		Str("mode", "api").
		Str("app", cfg.App.Name).
		Str("port", cfg.App.Port).
		Msg("Démarrage du service")

	// Repositories (mock pour le moment)
	reportRepo := infrastructure.NewInMemoryReportRepository()
	positionRepo := infrastructure.NewInMemoryPositionRepository()

	// Cache Redis (nil car pas de Redis en local pour l'instant)
	// var reportCache *cache.ReportCache = nil

	// Service avec les 3 dépendances
	reportService := application.NewReportService(reportRepo, positionRepo, nil)

	// Handler HTTP
	reportHandler := transport.NewReportHandler(reportService)

	// Container
	ctn := container.NewContainer(cfg, reportHandler)

	// Serveur HTTP
	srv := server.New(ctn)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.Start(); err != nil {
			log.Fatal().Err(err).Msg("Erreur lors du démarrage du serveur")
		}
	}()

	log.Info().Str("addr", ":"+cfg.App.Port).Msg("Serveur HTTP démarré")

	<-ctx.Done()

	log.Info().Msg("Arrêt du service en cours...")

	if err := srv.Shutdown(); err != nil {
		log.Error().Err(err).Msg("Erreur lors de l'arrêt du serveur")
	}

	log.Info().Msg("Service arrêté proprement")
}