package domain

import "context"

// Report représente un rapport de véhicule.
type Report struct {
	VehicleID string  `json:"vehicle_id"`
	Distance  float64 `json:"distance_km"`
	StartTime string  `json:"start_time"`
	EndTime   string  `json:"end_time"`
}

// Repository définit le contrat pour la persistance des rapports.
type Repository interface {
	Save(ctx context.Context, report *Report) error
	FindByVehicleID(ctx context.Context, vehicleID string) (*Report, error)
}