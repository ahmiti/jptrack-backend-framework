package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/jptrack/backend-framework/internal/modules/reports/domain"
	"github.com/jptrack/backend-framework/internal/platform/redis"
	"github.com/rs/zerolog/log"
)

const (
	reportKeyPrefix  = "report:"
	reportTTL        = 30 * time.Minute
	positionKeyPrefix = "position:latest:"
	positionTTL       = 5 * time.Minute
)

// ReportCache gère le cache Redis pour les rapports.
type ReportCache struct {
	client *redis.Client
}

// NewReportCache crée un nouveau cache de rapports.
func NewReportCache(client *redis.Client) *ReportCache {
	return &ReportCache{client: client}
}

// GetReport récupère un rapport depuis le cache.
func (c *ReportCache) GetReport(ctx context.Context, vehicleID string) (*domain.Report, error) {
	key := reportKeyPrefix + vehicleID

	var report domain.Report
	if err := c.client.GetJSON(ctx, key, &report); err != nil {
		return nil, err
	}

	log.Ctx(ctx).Debug().
		Str("vehicle_id", vehicleID).
		Msg("Rapport trouvé dans le cache Redis")

	return &report, nil
}

// SetReport sauvegarde un rapport dans le cache.
func (c *ReportCache) SetReport(ctx context.Context, report *domain.Report) error {
	key := reportKeyPrefix + report.VehicleID

	if err := c.client.SetJSON(ctx, key, report, reportTTL); err != nil {
		return fmt.Errorf("erreur cache rapport: %w", err)
	}

	log.Ctx(ctx).Debug().
		Str("vehicle_id", report.VehicleID).
		Msg("Rapport sauvegardé dans le cache Redis")

	return nil
}

// InvalidateReport invalide le cache d'un rapport.
func (c *ReportCache) InvalidateReport(ctx context.Context, vehicleID string) error {
	key := reportKeyPrefix + vehicleID
	return c.client.Delete(ctx, key)
}

// GetLatestPosition récupère la dernière position depuis le cache.
func (c *ReportCache) GetLatestPosition(ctx context.Context, vehicleID string) (*domain.Position, error) {
	key := positionKeyPrefix + vehicleID

	var pos domain.Position
	if err := c.client.GetJSON(ctx, key, &pos); err != nil {
		return nil, err
	}

	return &pos, nil
}

// SetLatestPosition sauvegarde la dernière position dans le cache.
func (c *ReportCache) SetLatestPosition(ctx context.Context, pos *domain.Position) error {
	key := positionKeyPrefix + pos.VehicleID
	return c.client.SetJSON(ctx, key, pos, positionTTL)
}