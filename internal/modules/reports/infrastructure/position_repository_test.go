package infrastructure

import (
	"context"
	"testing"
	"time"
)

func TestInMemoryPositionRepository_FindByVehicleID(t *testing.T) {
	repo := NewInMemoryPositionRepository()
	ctx := context.Background()

	now := time.Now().UTC()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	positions, err := repo.FindByVehicleID(ctx, "VEH-12345", startOfDay, endOfDay)
	if err != nil {
		t.Fatalf("FindByVehicleID a échoué: %v", err)
	}
	if len(positions) != 5 {
		t.Errorf("Nombre de positions = %d, attendu 5", len(positions))
	}
	t.Logf("✅ %d positions trouvées pour VEH-12345", len(positions))
}

func TestInMemoryPositionRepository_FindLatest(t *testing.T) {
	repo := NewInMemoryPositionRepository()
	ctx := context.Background()

	latest, err := repo.FindLatest(ctx, "VEH-12345")
	if err != nil {
		t.Fatalf("FindLatest a échoué: %v", err)
	}
	if latest.Latitude != 48.8620 {
		t.Errorf("Latitude = %f, attendu 48.8620", latest.Latitude)
	}
	t.Logf("✅ Dernière position: lat=%.4f lon=%.4f", latest.Latitude, latest.Longitude)
}

func TestInMemoryPositionRepository_VehicleNotFound(t *testing.T) {
	repo := NewInMemoryPositionRepository()
	ctx := context.Background()

	_, err := repo.FindLatest(ctx, "VEH-INCONNU")
	if err == nil {
		t.Error("On aurait dû avoir une erreur")
	}
	t.Logf("✅ Erreur attendue: %v", err)
}