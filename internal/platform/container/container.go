package container

import (
	"net/http"

	"github.com/jptrack/backend-framework/internal/modules/reports/transport"
	"github.com/jptrack/backend-framework/internal/platform/config"
	"github.com/jptrack/backend-framework/internal/platform/health"
	"github.com/jptrack/backend-framework/internal/platform/router"
)

// Container centralise toutes les dépendances de l'application.
type Container struct {
	Config        config.Config
	Router        http.Handler
	Handler       *transport.ReportHandler
	HealthHandler *health.Handler
}

// NewContainer crée un nouveau container avec toutes les dépendances.
func NewContainer(cfg config.Config, reportHandler *transport.ReportHandler) *Container {
	healthHandler := health.NewHandler(cfg.App.Version)

	// Enregistrer les checkers selon les connexions disponibles.
	// Exemple : healthHandler.Register("postgres", func(ctx context.Context) error { return pgClient.Ping() })
	// Exemple : healthHandler.Register("redis",    func(ctx context.Context) error { return redisClient.Ping(ctx).Err() })

	r := router.NewRouter(router.Options{
		ReportHandler: reportHandler,
		HealthHandler: healthHandler,
		JWTSecret:     cfg.Auth.JWTSecret,
		JWTIssuer:     cfg.Auth.JWTIssuer,
	})

	return &Container{
		Config:        cfg,
		Router:        r,
		Handler:       reportHandler,
		HealthHandler: healthHandler,
	}
}