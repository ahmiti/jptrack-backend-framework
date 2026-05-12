package cmd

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
	"github.com/spf13/cobra"
)

var apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Démarre le serveur HTTP REST",
	RunE:  runAPI,
}

func runAPI(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger.Init(cfg.App.Name, cfg.Logging.Level, cfg.Logging.Format)

	log.Info().
		Str("mode", "api").
		Str("app", cfg.App.Name).
		Str("port", cfg.App.Port).
		Msg("Démarrage du service")

	reportRepo := infrastructure.NewInMemoryReportRepository()
	positionRepo := infrastructure.NewInMemoryPositionRepository()
	reportService := application.NewReportService(reportRepo, positionRepo, nil)
	reportHandler := transport.NewReportHandler(reportService)

	ctn := container.NewContainer(cfg, reportHandler)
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
	return nil
}
