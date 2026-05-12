package scylla

import (
	"context"
	"fmt"
	"time"

	"github.com/gocql/gocql"
	"github.com/jptrack/backend-framework/internal/modules/reports/domain"
	"github.com/jptrack/backend-framework/internal/platform/database/scylla"
)

// PositionRepository implémente domain.PositionRepository avec ScyllaDB.
type PositionRepository struct {
	client *scylla.Client
}

// NewPositionRepository crée un nouveau repository de positions.
func NewPositionRepository(client *scylla.Client) *PositionRepository {
	return &PositionRepository{client: client}
}

// FindByVehicleID récupère les positions d'un véhicule sur une période.
func (r *PositionRepository) FindByVehicleID(ctx context.Context, vehicleID string, start, end time.Time) ([]domain.Position, error) {
	query := `SELECT vehicle_id, latitude, longitude, speed, timestamp 
	          FROM vehicle_positions 
	          WHERE vehicle_id = ? AND timestamp >= ? AND timestamp <= ? 
	          ORDER BY timestamp ASC`

	iter := r.client.Session().Query(query, vehicleID, start, end).
		WithContext(ctx).
		PageSize(5000).
		Iter()

	var positions []domain.Position
	scanner := iter.Scanner()

	for scanner.Next() {
		var p domain.Position
		if err := scanner.Scan(&p.VehicleID, &p.Latitude, &p.Longitude, &p.Speed, &p.Timestamp); err != nil {
			return nil, fmt.Errorf("erreur scan position: %w", err)
		}
		positions = append(positions, p)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("erreur itération positions: %w", err)
	}

	return positions, nil
}

// FindLatest récupère la dernière position connue d'un véhicule.
func (r *PositionRepository) FindLatest(ctx context.Context, vehicleID string) (*domain.Position, error) {
	query := `SELECT vehicle_id, latitude, longitude, speed, timestamp 
	          FROM vehicle_positions 
	          WHERE vehicle_id = ? 
	          ORDER BY timestamp DESC 
	          LIMIT 1`

	var p domain.Position
	err := r.client.Session().Query(query, vehicleID).
		WithContext(ctx).
		Scan(&p.VehicleID, &p.Latitude, &p.Longitude, &p.Speed, &p.Timestamp)

	if err == gocql.ErrNotFound {
		return nil, fmt.Errorf("aucune position trouvée pour le véhicule %s", vehicleID)
	}
	if err != nil {
		return nil, fmt.Errorf("erreur ScyllaDB FindLatest: %w", err)
	}

	return &p, nil
}
