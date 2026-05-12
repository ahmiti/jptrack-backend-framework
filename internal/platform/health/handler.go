package health

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

// Checker est une fonction qui vérifie la santé d'une dépendance.
type Checker func(ctx context.Context) error

// Status représente l'état global du service.
type Status struct {
	Status     string            `json:"status"`
	Version    string            `json:"version"`
	Timestamp  string            `json:"timestamp"`
	Checks     map[string]Check  `json:"checks,omitempty"`
}

// Check représente le résultat d'une vérification individuelle.
type Check struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// Handler gère les endpoints /health et /ready.
type Handler struct {
	version  string
	checkers map[string]Checker
	mu       sync.RWMutex
}

// NewHandler crée un nouveau handler de santé.
func NewHandler(version string) *Handler {
	return &Handler{
		version:  version,
		checkers: make(map[string]Checker),
	}
}

// Register ajoute un checker nommé (ex: "postgres", "redis", "scylla").
func (h *Handler) Register(name string, checker Checker) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.checkers[name] = checker
	log.Info().Str("check", name).Msg("Health checker enregistré")
}

// LiveHandler répond toujours 200 — le processus tourne (liveness probe).
func (h *Handler) LiveHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(Status{
		Status:    "alive",
		Version:   h.version,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// ReadyHandler vérifie toutes les dépendances (readiness probe).
// Retourne 200 si tout est OK, 503 sinon.
func (h *Handler) ReadyHandler(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	checkers := make(map[string]Checker, len(h.checkers))
	for k, v := range h.checkers {
		checkers[k] = v
	}
	h.mu.RUnlock()

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	checks := make(map[string]Check, len(checkers))
	allOK := true

	type result struct {
		name string
		err  error
	}

	results := make(chan result, len(checkers))

	for name, checker := range checkers {
		go func(n string, c Checker) {
			results <- result{name: n, err: c(ctx)}
		}(name, checker)
	}

	for range checkers {
		r := <-results
		if r.err != nil {
			allOK = false
			checks[r.name] = Check{Status: "fail", Message: r.err.Error()}
			log.Warn().Str("check", r.name).Err(r.err).Msg("Health check échoué")
		} else {
			checks[r.name] = Check{Status: "pass"}
		}
	}

	status := Status{
		Version:   h.version,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Checks:    checks,
	}

	w.Header().Set("Content-Type", "application/json")

	if allOK {
		status.Status = "ready"
		w.WriteHeader(http.StatusOK)
	} else {
		status.Status = "degraded"
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	_ = json.NewEncoder(w).Encode(status)
}
