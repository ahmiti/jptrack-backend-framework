package application

import (
	"context"
	"testing"
	"time"

	"github.com/jptrack/backend-framework/internal/modules/reports/infrastructure"
)

func TestGenerateReport_Success(t *testing.T) {
	reportRepo := infrastructure.NewInMemoryReportRepository()
	posRepo := infrastructure.NewInMemoryPositionRepository()
	service := NewReportService(reportRepo, posRepo, nil)

	ctx := context.Background()
	report, err := service.GenerateReport(ctx, "VEH-12345")

	if err != nil {
		t.Fatalf("GenerateReport a échoué: %v", err)
	}
	if report == nil {
		t.Fatal("Report ne devrait pas être nil")
	}
	if report.VehicleID != "VEH-12345" {
		t.Errorf("VehicleID = %s, attendu VEH-12345", report.VehicleID)
	}
	if report.Distance <= 0 {
		t.Errorf("Distance = %f, devrait être > 0", report.Distance)
	}
	if report.StartTime == "" {
		t.Error("StartTime ne devrait pas être vide")
	}
	if report.EndTime == "" {
		t.Error("EndTime ne devrait pas être vide")
	}
	t.Logf("✅ Report généré: %+v", report)
}

func TestGenerateReport_VehicleNotFound(t *testing.T) {
	reportRepo := infrastructure.NewInMemoryReportRepository()
	posRepo := infrastructure.NewInMemoryPositionRepository()
	service := NewReportService(reportRepo, posRepo, nil)

	ctx := context.Background()
	_, err := service.GenerateReport(ctx, "VEH-INEXISTANT")

	if err == nil {
		t.Error("On aurait dû avoir une erreur")
	}
	t.Logf("✅ Erreur attendue: %v", err)
}

func TestGetReport_Success(t *testing.T) {
	reportRepo := infrastructure.NewInMemoryReportRepository()
	posRepo := infrastructure.NewInMemoryPositionRepository()
	service := NewReportService(reportRepo, posRepo, nil)

	ctx := context.Background()

	_, err := service.GenerateReport(ctx, "VEH-12345")
	if err != nil {
		t.Fatalf("Erreur lors de la génération: %v", err)
	}

	report, err := service.GetReport(ctx, "VEH-12345")
	if err != nil {
		t.Fatalf("GetReport a échoué: %v", err)
	}
	if report.VehicleID != "VEH-12345" {
		t.Errorf("VehicleID = %s, attendu VEH-12345", report.VehicleID)
	}
	t.Logf("✅ Report récupéré: %+v", report)
}

func TestGetReport_NotFound(t *testing.T) {
	reportRepo := infrastructure.NewInMemoryReportRepository()
	posRepo := infrastructure.NewInMemoryPositionRepository()
	service := NewReportService(reportRepo, posRepo, nil)

	ctx := context.Background()
	_, err := service.GetReport(ctx, "INCONNU")

	if err == nil {
		t.Error("On aurait dû avoir une erreur 404")
	}
	t.Logf("✅ Erreur attendue: %v", err)
}

func TestCalculateDistance(t *testing.T) {
	reportRepo := infrastructure.NewInMemoryReportRepository()
	posRepo := infrastructure.NewInMemoryPositionRepository()
	service := NewReportService(reportRepo, posRepo, nil)

	ctx := context.Background()

	now := time.Now().UTC()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	// Appel direct via le service au lieu d'accéder au champ interne
	dist, err := service.CalculateDistance(ctx, "VEH-12345", startOfDay, endOfDay)
	if err != nil {
		t.Fatalf("CalculateDistance a échoué: %v", err)
	}
	if dist <= 0 {
		t.Errorf("Distance = %f, devrait être > 0", dist)
	}
	t.Logf("✅ Distance calculée: %.4f km", dist)
}
