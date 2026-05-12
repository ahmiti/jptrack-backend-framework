package worker

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// JobHandler est une fonction qui traite un job.
type JobHandler func(ctx context.Context, payload []byte) error

// JobStatus représente l'état d'un job.
type JobStatus string

const (
	JobStatusPending    JobStatus = "pending"
	JobStatusRunning    JobStatus = "running"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
	JobStatusRetrying   JobStatus = "retrying"
	JobStatusDeadLetter JobStatus = "dead_letter"
)

// Job représente une tâche à exécuter.
type Job struct {
	ID          string        `json:"id"`
	Type        string        `json:"type"`
	Payload     []byte        `json:"payload"`
	Status      JobStatus     `json:"status"`
	Retries     int           `json:"retries"`
	MaxRetries  int           `json:"max_retries"`
	CreatedAt   time.Time     `json:"created_at"`
	StartedAt   *time.Time    `json:"started_at,omitempty"`
	CompletedAt *time.Time    `json:"completed_at,omitempty"`
	Error       string        `json:"error,omitempty"`
}

// JobManager gère l'exécution des jobs avec un pool de workers.
type JobManager struct {
	workers   int
	jobQueue  chan *Job
	handlers  map[string]JobHandler
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
	mu        sync.RWMutex
	running   bool
}

// NewJobManager crée un nouveau job manager.
func NewJobManager(workers int) *JobManager {
	ctx, cancel := context.WithCancel(context.Background())

	return &JobManager{
		workers:  workers,
		jobQueue: make(chan *Job, 1000),
		handlers: make(map[string]JobHandler),
		ctx:      ctx,
		cancel:   cancel,
	}
}

// RegisterHandler enregistre un handler pour un type de job.
func (jm *JobManager) RegisterHandler(jobType string, handler JobHandler) {
	jm.handlers[jobType] = handler
	log.Info().Str("job_type", jobType).Msg("Handler de job enregistré")
}

// Start démarre le pool de workers.
func (jm *JobManager) Start() {
	jm.mu.Lock()
	if jm.running {
		jm.mu.Unlock()
		return
	}
	jm.running = true
	jm.mu.Unlock()

	log.Info().Int("workers", jm.workers).Msg("Démarrage du pool de workers")

	for i := 0; i < jm.workers; i++ {
		jm.wg.Add(1)
		go jm.worker(i)
	}
}

// Stop arrête le pool de workers proprement.
func (jm *JobManager) Stop() {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	if !jm.running {
		return
	}

	log.Info().Msg("Arrêt du job manager...")
	jm.cancel()

	// Attendre que les workers finissent
	done := make(chan struct{})
	go func() {
		jm.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Info().Msg("Tous les workers arrêtés")
	case <-time.After(30 * time.Second):
		log.Warn().Msg("Timeout lors de l'arrêt des workers")
	}

	close(jm.jobQueue)
	jm.running = false
}

// Submit soumet un job à la file d'attente.
func (jm *JobManager) Submit(jobType string, payload []byte, maxRetries int) (*Job, error) {
	job := &Job{
		ID:         uuid.New().String(),
		Type:       jobType,
		Payload:    payload,
		Status:     JobStatusPending,
		MaxRetries: maxRetries,
		CreatedAt:  time.Now(),
	}

	jm.jobQueue <- job

	log.Info().
		Str("job_id", job.ID).
		Str("job_type", job.Type).
		Msg("Job soumis")

	return job, nil
}

func (jm *JobManager) worker(id int) {
	defer jm.wg.Done()

	log.Info().Int("worker_id", id).Msg("Worker démarré")

	for {
		select {
		case <-jm.ctx.Done():
			log.Info().Int("worker_id", id).Msg("Worker arrêté")
			return

		case job, ok := <-jm.jobQueue:
			if !ok {
				return
			}
			jm.processJob(job)
		}
	}
}

func (jm *JobManager) processJob(job *Job) {
	handler, exists := jm.handlers[job.Type]
	if !exists {
		log.Error().
			Str("job_id", job.ID).
			Str("job_type", job.Type).
			Msg("Aucun handler trouvé pour ce type de job")
		job.Status = JobStatusDeadLetter
		job.Error = "handler not found"
		return
	}

	now := time.Now()
	job.StartedAt = &now
	job.Status = JobStatusRunning

	log.Info().
		Str("job_id", job.ID).
		Str("job_type", job.Type).
		Int("retry", job.Retries).
		Msg("Début du traitement du job")

	ctx := log.With().
		Str("job_id", job.ID).
		Str("job_type", job.Type).
		Logger().WithContext(jm.ctx)

	err := handler(ctx, job.Payload)
	if err != nil {
		job.Retries++

		if job.Retries <= job.MaxRetries {
			job.Status = JobStatusRetrying
			job.Error = err.Error()

			log.Warn().
				Str("job_id", job.ID).
				Int("retry", job.Retries).
				Int("max_retries", job.MaxRetries).
				Err(err).
				Msg("Échec du job, nouvelle tentative")

			// Réinsérer dans la file avec délai exponentiel
			go func() {
				backoff := time.Duration(job.Retries*job.Retries) * time.Second
				time.Sleep(backoff)
				jm.jobQueue <- job
			}()
			return
		}

		job.Status = JobStatusFailed
		job.Error = err.Error()

		log.Error().
			Str("job_id", job.ID).
			Int("retries", job.Retries).
			Err(err).
			Msg("Job échoué définitivement (max retries atteint)")
		return
	}

	completedAt := time.Now()
	job.CompletedAt = &completedAt
	job.Status = JobStatusCompleted

	log.Info().
		Str("job_id", job.ID).
		Dur("duration", time.Since(*job.StartedAt)).
		Msg("Job terminé avec succès")
}