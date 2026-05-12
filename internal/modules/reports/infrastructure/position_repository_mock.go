package infrastructure

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jptrack/backend-framework/internal/modules/reports/domain"
)

// InMemoryPositionRepository est un mock en mémoire pour les positions.
type InMemoryPositionRepository struct {
	mu        sync.RWMutex
	positions map[string][]domain.Position
}

// NewInMemoryPositionRepository crée un mock avec des données de test.
func NewInMemoryPositionRepository() *InMemoryPositionRepository {
	repo := &InMemoryPositionRepository{
		positions: make(map[string][]domain.Position),
	}

	// Données de test : un trajet pour VEH-12345
	now := time.Now().UTC()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	repo.positions["VEH-12345"] = []domain.Position{
		{VehicleID: "VEH-12345", Latitude: 48.8566, Longitude: 2.3522, Speed: 0, Timestamp: startOfDay},
		{VehicleID: "VEH-12345", Latitude: 48.8570, Longitude: 2.3530, Speed: 30, Timestamp: startOfDay.Add(10 * time.Minute)},
		{VehicleID: "VEH-12345", Latitude: 48.8580, Longitude: 2.3550, Speed: 50, Timestamp: startOfDay.Add(20 * time.Minute)},
		{VehicleID: "VEH-12345", Latitude: 48.8600, Longitude: 2.3580, Speed: 45, Timestamp: startOfDay.Add(30 * time.Minute)},
		{VehicleID: "VEH-12345", Latitude: 48.8620, Longitude: 2.3600, Speed: 30, Timestamp: startOfDay.Add(40 * time.Minute)},
	}

	return repo
}

func (r *InMemoryPositionRepository) FindByVehicleID(ctx context.Context, vehicleID string, start, end time.Time) ([]domain.Position, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	allPositions, exists := r.positions[vehicleID]
	if !exists {
		return nil, fmt.Errorf("aucune position pour le véhicule %s", vehicleID)
	}

	var filtered []domain.Position
	for _, p := range allPositions {
		if (p.Timestamp.Equal(start) || p.Timestamp.After(start)) &&
			(p.Timestamp.Equal(end) || p.Timestamp.Before(end)) {
			filtered = append(filtered, p)
		}
	}

	return filtered, nil
}

func (r *InMemoryPositionRepository) FindLatest(ctx context.Context, vehicleID string) (*domain.Position, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	positions, exists := r.positions[vehicleID]
	if !exists || len(positions) == 0 {
		return nil, fmt.Errorf("aucune position pour le véhicule %s", vehicleID)
	}

	latest := positions[len(positions)-1]
	return &latest, nil
}