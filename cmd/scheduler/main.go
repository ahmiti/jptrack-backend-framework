package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jptrack/backend-framework/internal/platform/config"
	"github.com/jptrack/backend-framework/internal/platform/logger"
	"github.com/jptrack/backend-framework/internal/platform/scheduler"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger.Init(cfg.App.Name+"-scheduler", cfg.Logging.Level, cfg.Logging.Format)

	log.Info().
		Str("mode", "scheduler").
		Str("app", cfg.App.Name).
		Msg("Démarrage du scheduler")

	sched := scheduler.New()

	// Tâche quotidienne à 02:00:00 (avec secondes)
	sched.AddTask("daily-report", "0 0 2 * * *", func(ctx context.Context) error {
		log.Ctx(ctx).Info().Msg("Exécution du rapport quotidien")
		return nil
	})

	// Tâche horaire à la minute 0 (avec secondes)
	sched.AddTask("cache-cleanup", "0 0 * * * *", func(ctx context.Context) error {
		log.Ctx(ctx).Info().Msg("Nettoyage du cache Redis")
		return nil
	})

	// Tâche toutes les 30 secondes
	sched.AddTaskWithInterval("internal-health", 30*time.Second, func(ctx context.Context) error {
		log.Ctx(ctx).Debug().Msg("Health check interne OK")
		return nil
	})

	sched.Start()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	log.Info().Msg("Arrêt du scheduler en cours...")
	sched.Stop()
	log.Info().Msg("Scheduler arrêté proprement")
}