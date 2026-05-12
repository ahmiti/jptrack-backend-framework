package application

import (
	"context"
	"fmt"
	"time"

	"github.com/jptrack/backend-framework/internal/modules/reports/domain"
	"github.com/jptrack/backend-framework/internal/modules/reports/infrastructure/cache"
	apperrors "github.com/jptrack/backend-framework/internal/platform/errors"
	"github.com/rs/zerolog/log"
)

type ReportService struct {
	repo     domain.Repository
	posRepo  domain.PositionRepository
	cache    *cache.ReportCache
	distCalc *domain.DistanceCalculator
}

func NewReportService(
	repo domain.Repository,
	posRepo domain.PositionRepository,
	reportCache *cache.ReportCache,
) *ReportService {
	return &ReportService{
		repo:     repo,
		posRepo:  posRepo,
		cache:    reportCache,
		distCalc: domain.NewDistanceCalculator(),
	}
}

func (s *ReportService) GenerateReport(ctx context.Context, vehicleID string) (*domain.Report, error) {
	log.Ctx(ctx).Info().
		Str("vehicle_id", vehicleID).
		Msg("Génération d'un rapport avec calcul de distance")

	// Vérifier le cache si disponible
	if s.cache != nil {
		if cached, err := s.cache.GetReport(ctx, vehicleID); err == nil {
			log.Ctx(ctx).Info().Str("vehicle_id", vehicleID).Msg("Rapport récupéré du cache")
			return cached, nil
		}
	}

	now := time.Now().UTC()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour).Add(-time.Second)

	positions, err := s.posRepo.FindByVehicleID(ctx, vehicleID, startOfDay, endOfDay)
	if err != nil {
		return nil, apperrors.NewInternal("Erreur lors de la récupération des positions", err)
	}

	if len(positions) == 0 {
		return nil, apperrors.NewNotFound(fmt.Sprintf("Aucune position trouvée pour le véhicule %s aujourd'hui", vehicleID))
	}

	distance := s.distCalc.TotalDistance(positions)

	report := &domain.Report{
		VehicleID: vehicleID,
		Distance:  distance,
		StartTime: positions[0].Timestamp.Format(time.RFC3339),
		EndTime:   positions[len(positions)-1].Timestamp.Format(time.RFC3339),
	}

	if err := s.repo.Save(ctx, report); err != nil {
		return nil, apperrors.NewInternal("Erreur lors de la sauvegarde du rapport", err)
	}

	if s.cache != nil {
		if err := s.cache.SetReport(ctx, report); err != nil {
			log.Ctx(ctx).Warn().Err(err).Msg("Échec de la mise en cache du rapport")
		}
	}

	return report, nil
}

func (s *ReportService) GetReport(ctx context.Context, vehicleID string) (*domain.Report, error) {
	log.Ctx(ctx).Info().Str("vehicle_id", vehicleID).Msg("Récupération d'un rapport")

	if s.cache != nil {
		if cached, err := s.cache.GetReport(ctx, vehicleID); err == nil {
			return cached, nil
		}
	}

	report, err := s.repo.FindByVehicleID(ctx, vehicleID)
	if err != nil {
		return nil, apperrors.NewNotFound("Rapport non trouvé")
	}

	if s.cache != nil {
		if err := s.cache.SetReport(ctx, report); err != nil {
			log.Ctx(ctx).Warn().Err(err).Msg("Échec de la mise en cache")
		}
	}

	return report, nil
}

func (s *ReportService) CalculateDistance(ctx context.Context, vehicleID string, start, end time.Time) (float64, error) {
	positions, err := s.posRepo.FindByVehicleID(ctx, vehicleID, start, end)
	if err != nil {
		return 0, apperrors.NewInternal("Erreur récupération positions", err)
	}

	return s.distCalc.TotalDistance(positions), nil
}

func (s *ReportService) GetLatestPosition(ctx context.Context, vehicleID string) (*domain.Position, error) {
	if s.cache != nil {
		if cached, err := s.cache.GetLatestPosition(ctx, vehicleID); err == nil {
			return cached, nil
		}
	}

	pos, err := s.posRepo.FindLatest(ctx, vehicleID)
	if err != nil {
		return nil, apperrors.NewNotFound("Position non trouvée")
	}

	if s.cache != nil {
		if err := s.cache.SetLatestPosition(ctx, pos); err != nil {
			log.Ctx(ctx).Warn().Err(err).Msg("Échec cache position")
		}
	}

	return pos, nil
}
