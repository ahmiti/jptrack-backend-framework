package transport

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jptrack/backend-framework/internal/modules/reports/application"
	apperrors "github.com/jptrack/backend-framework/internal/platform/errors"
	"github.com/rs/zerolog/log"
)

type ReportHandler struct {
	service *application.ReportService
}

func NewReportHandler(service *application.ReportService) *ReportHandler {
	return &ReportHandler{service: service}
}

func (h *ReportHandler) GenerateReport(w http.ResponseWriter, r *http.Request) {
	var request struct {
		VehicleID string `json:"vehicle_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, r, apperrors.NewBadRequest("Corps de requête invalide"))
		return
	}

	if request.VehicleID == "" {
		writeError(w, r, apperrors.NewValidation("Le champ vehicle_id est requis"))
		return
	}

	report, err := h.service.GenerateReport(r.Context(), request.VehicleID)
	if err != nil {
		log.Error().Err(err).Str("vehicle_id", request.VehicleID).Msg("Erreur GenerateReport")
		writeError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, report)
}

func (h *ReportHandler) GetReport(w http.ResponseWriter, r *http.Request) {
	vehicleID := chi.URLParam(r, "vehicleID")

	if vehicleID == "" {
		writeError(w, r, apperrors.NewValidation("L'ID du véhicule est requis"))
		return
	}

	report, err := h.service.GetReport(r.Context(), vehicleID)
	if err != nil {
		log.Error().Err(err).Str("vehicle_id", vehicleID).Msg("Erreur GetReport")
		writeError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, report)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Error().Err(err).Msg("Erreur encodage JSON")
	}
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *apperrors.AppError
	var status int

	switch e := err.(type) {
	case *apperrors.AppError:
		appErr = e
		status = e.HTTPStatus
	default:
		appErr = &apperrors.AppError{
			Code:       apperrors.CodeInternal,
			Message:    err.Error(),
			HTTPStatus: http.StatusInternalServerError,
		}
		status = http.StatusInternalServerError
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	resp := map[string]string{
		"code":    appErr.Code,
		"message": appErr.Message,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Error().Err(err).Msg("Erreur encodage erreur JSON")
	}
}