package domain

import (
	"context"
	"time"
)

// Position représente une position GPS d'un véhicule.
type Position struct {
	VehicleID string    `json:"vehicle_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Speed     float64   `json:"speed_kmh"`
	Timestamp time.Time `json:"timestamp"`
}

// PositionRepository définit le contrat pour lire les positions.
type PositionRepository interface {
	FindByVehicleID(ctx context.Context, vehicleID string, start, end time.Time) ([]Position, error)
	FindLatest(ctx context.Context, vehicleID string) (*Position, error)
}