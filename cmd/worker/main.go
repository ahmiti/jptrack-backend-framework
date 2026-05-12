package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/jptrack/backend-framework/internal/platform/config"
	"github.com/jptrack/backend-framework/internal/platform/logger"
	"github.com/jptrack/backend-framework/internal/platform/worker"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger.Init(cfg.App.Name+"-worker", cfg.Logging.Level, cfg.Logging.Format)

	log.Info().
		Str("mode", "worker").
		Str("app", cfg.App.Name).
		Int("workers", 4).
		Msg("Démarrage du worker")

	// Créer le job manager
	jobManager := worker.NewJobManager(4)

	// Enregistrer les handlers de jobs
	jobManager.RegisterHandler("report.generate", func(ctx context.Context, payload []byte) error {
		log.Ctx(ctx).Info().
			Str("job_type", "report.generate").
			RawJSON("payload", payload).
			Msg("Traitement d'un job de génération de rapport")
		// TODO: Logique métier réelle
		return nil
	})

	jobManager.RegisterHandler("distance.calculate", func(ctx context.Context, payload []byte) error {
		log.Ctx(ctx).Info().
			Str("job_type", "distance.calculate").
			RawJSON("payload", payload).
			Msg("Traitement d'un job de calcul de distance")
		// TODO: Logique métier réelle
		return nil
	})

	// Démarrer le job manager
	jobManager.Start()

	// Graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	log.Info().Msg("Arrêt du worker en cours...")
	jobManager.Stop()
	log.Info().Msg("Worker arrêté proprement")
}