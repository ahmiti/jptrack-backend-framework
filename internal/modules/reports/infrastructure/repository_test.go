package infrastructure

import (
	"context"
	"testing"

	"github.com/jptrack/backend-framework/internal/modules/reports/domain"
)

func TestInMemoryReportRepository_SaveAndFind(t *testing.T) {
	repo := NewInMemoryReportRepository()
	ctx := context.Background()

	report := &domain.Report{
		VehicleID: "VEH-001",
		Distance:  150.5,
		StartTime: "2026-05-10T00:00:00Z",
		EndTime:   "2026-05-10T23:59:59Z",
	}

	// Sauvegarder
	err := repo.Save(ctx, report)
	if err != nil {
		t.Fatalf("Save a échoué: %v", err)
	}

	// Récupérer
	found, err := repo.FindByVehicleID(ctx, "VEH-001")
	if err != nil {
		t.Fatalf("FindByVehicleID a échoué: %v", err)
	}
	if found.VehicleID != "VEH-001" {
		t.Errorf("VehicleID = %s, attendu VEH-001", found.VehicleID)
	}
	if found.Distance != 150.5 {
		t.Errorf("Distance = %f, attendu 150.5", found.Distance)
	}
	t.Logf("✅ Report sauvegardé et retrouvé: %+v", found)
}

func TestInMemoryReportRepository_NotFound(t *testing.T) {
	repo := NewInMemoryReportRepository()
	ctx := context.Background()

	_, err := repo.FindByVehicleID(ctx, "INEXISTANT")
	if err == nil {
		t.Error("On aurait dû avoir une erreur")
	}
	t.Logf("✅ Erreur attendue: %v", err)
}