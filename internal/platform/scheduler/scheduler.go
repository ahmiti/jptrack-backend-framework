package scheduler

import (
	"context"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/rs/zerolog/log"
)

// TaskFunc est une fonction exécutée par une tâche planifiée.
type TaskFunc func(ctx context.Context) error

// Scheduler gère les tâches planifiées.
type Scheduler struct {
	cron   *cron.Cron
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// New crée un nouveau scheduler.
func New() *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())

	return &Scheduler{
		cron: cron.New(
			cron.WithSeconds(),
			cron.WithLocation(time.UTC),
		),
		ctx:    ctx,
		cancel: cancel,
	}
}

// AddTask ajoute une tâche avec une expression cron standard.
func (s *Scheduler) AddTask(name, cronExpr string, fn TaskFunc) {
	_, err := s.cron.AddFunc(cronExpr, func() {
		ctx := log.With().
			Str("task", name).
			Str("cron", cronExpr).
			Logger().WithContext(s.ctx)

		log.Ctx(ctx).Info().Msg("Tâche planifiée démarrée")

		if err := fn(ctx); err != nil {
			log.Ctx(ctx).Error().Err(err).Msg("Tâche planifiée échouée")
			return
		}

		log.Ctx(ctx).Info().Msg("Tâche planifiée terminée")
	})

	if err != nil {
		log.Error().
			Str("task", name).
			Str("cron", cronExpr).
			Err(err).
			Msg("Erreur lors de l'ajout de la tâche")
		return
	}

	log.Info().
		Str("task", name).
		Str("cron", cronExpr).
		Msg("Tâche planifiée ajoutée")
}

// AddTaskWithInterval ajoute une tâche avec un intervalle simple.
func (s *Scheduler) AddTaskWithInterval(name string, interval time.Duration, fn TaskFunc) {
	s.wg.Add(1)

	go func() {
		defer s.wg.Done()

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-s.ctx.Done():
				return
			case <-ticker.C:
				ctx := log.With().
					Str("task", name).
					Str("interval", interval.String()).
					Logger().WithContext(s.ctx)

				if err := fn(ctx); err != nil {
					log.Ctx(ctx).Error().Err(err).Msg("Tâche périodique échouée")
				}
			}
		}
	}()

	log.Info().
		Str("task", name).
		Str("interval", interval.String()).
		Msg("Tâche périodique ajoutée")
}

// Start démarre le scheduler.
func (s *Scheduler) Start() {
	log.Info().Msg("Scheduler démarré")
	s.cron.Start()
}

// Stop arrête le scheduler proprement.
func (s *Scheduler) Stop() {
	log.Info().Msg("Arrêt du scheduler...")

	s.cancel()
	s.wg.Wait()

	ctx := s.cron.Stop()
	<-ctx.Done()

	log.Info().Msg("Scheduler arrêté")
}