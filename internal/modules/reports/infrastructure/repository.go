package infrastructure

import (
	"context"
	"fmt"
	"sync"

	"github.com/jptrack/backend-framework/internal/modules/reports/domain"
)

// InMemoryReportRepository est une implémentation en mémoire du Repository.
type InMemoryReportRepository struct {
	mu      sync.RWMutex
	reports map[string]*domain.Report
}

// NewInMemoryReportRepository crée un nouveau repository en mémoire.
func NewInMemoryReportRepository() *InMemoryReportRepository {
	return &InMemoryReportRepository{
		reports: make(map[string]*domain.Report),
	}
}

// Save sauvegarde un rapport en mémoire.
func (r *InMemoryReportRepository) Save(ctx context.Context, report *domain.Report) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.reports[report.VehicleID] = report
	return nil
}

// FindByVehicleID recherche un rapport par l'ID du véhicule.
func (r *InMemoryReportRepository) FindByVehicleID(ctx context.Context, vehicleID string) (*domain.Report, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	report, exists := r.reports[vehicleID]
	if !exists {
		return nil, fmt.Errorf("rapport non trouvé pour le véhicule %s", vehicleID)
	}

	return report, nil
}