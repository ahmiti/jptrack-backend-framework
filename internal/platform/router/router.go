package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/jptrack/backend-framework/internal/modules/reports/transport"
	"github.com/jptrack/backend-framework/internal/platform/health"
	"github.com/jptrack/backend-framework/internal/platform/middleware"
)

// Options regroupe les dépendances du routeur.
type Options struct {
	ReportHandler *transport.ReportHandler
	HealthHandler *health.Handler
	JWTSecret     string
	JWTIssuer     string
}

// NewRouter crée et configure le routeur HTTP principal.
func NewRouter(opts Options) http.Handler {
	r := chi.NewRouter()

	// Middlewares globaux
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.RequestIDMiddleware)
	r.Use(middleware.StructuredLoggerMiddleware)
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.MetricsMiddleware)

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Use(chimiddleware.Timeout(30_000_000_000)) // 30s

	// Routes publiques (pas d'auth)
	r.Get("/health", opts.HealthHandler.LiveHandler)
	r.Get("/ready", opts.HealthHandler.ReadyHandler)
	r.Handle("/metrics", promhttp.Handler())

	// Routes protégées par JWT
	r.Group(func(r chi.Router) {
		if opts.JWTSecret != "" {
			r.Use(middleware.JWTMiddleware(middleware.AuthConfig{
				Secret:     opts.JWTSecret,
				Issuer:     opts.JWTIssuer,
				SkipRoutes: []string{"/health", "/ready", "/metrics"},
			}))
		}

		r.Route("/api/v1", func(r chi.Router) {
			r.Route("/reports", func(r chi.Router) {
				r.Post("/", opts.ReportHandler.GenerateReport)
				r.Get("/{vehicleID}", opts.ReportHandler.GetReport)
			})
		})
	})

	return r
}