package errors

import (
	"errors"
	"net/http"
	"testing"
)

func TestNewNotFound(t *testing.T) {
	err := NewNotFound("Véhicule introuvable")

	if err.Code != CodeNotFound {
		t.Errorf("Code = %s, attendu %s", err.Code, CodeNotFound)
	}
	if err.Message != "Véhicule introuvable" {
		t.Errorf("Message = %s, attendu 'Véhicule introuvable'", err.Message)
	}
	if err.HTTPStatus != http.StatusNotFound {
		t.Errorf("HTTPStatus = %d, attendu %d", err.HTTPStatus, http.StatusNotFound)
	}
	if err.Err != nil {
		t.Error("Err devrait être nil")
	}
	t.Logf("✅ NewNotFound: %v", err)
}

func TestNewValidation(t *testing.T) {
	err := NewValidation("Champ requis")

	if err.Code != CodeValidation {
		t.Errorf("Code = %s, attendu %s", err.Code, CodeValidation)
	}
	if err.HTTPStatus != http.StatusBadRequest {
		t.Errorf("HTTPStatus = %d, attendu %d", err.HTTPStatus, http.StatusBadRequest)
	}
	t.Logf("✅ NewValidation: %v", err)
}

func TestNewInternal(t *testing.T) {
	cause := errors.New("connexion refusée")
	err := NewInternal("Erreur base de données", cause)

	if err.Code != CodeInternal {
		t.Errorf("Code = %s, attendu %s", err.Code, CodeInternal)
	}
	if err.HTTPStatus != http.StatusInternalServerError {
		t.Errorf("HTTPStatus = %d, attendu %d", err.HTTPStatus, http.StatusInternalServerError)
	}
	if err.Err != cause {
		t.Error("Err devrait être la cause")
	}
	if !errors.Is(err, cause) {
		t.Error("errors.Is devrait retrouver la cause")
	}
	t.Logf("✅ NewInternal: %v", err)
}

func TestNewBadRequest(t *testing.T) {
	err := NewBadRequest("JSON invalide")

	if err.Code != CodeBadRequest {
		t.Errorf("Code = %s, attendu %s", err.Code, CodeBadRequest)
	}
	if err.HTTPStatus != http.StatusBadRequest {
		t.Errorf("HTTPStatus = %d, attendu %d", err.HTTPStatus, http.StatusBadRequest)
	}
	t.Logf("✅ NewBadRequest: %v", err)
}

func TestAppError_Error(t *testing.T) {
	cause := errors.New("timeout")
	err := NewInternal("Échec requête", cause)

	expected := "[INTERNAL_ERROR] Échec requête: timeout"
	if err.Error() != expected {
		t.Errorf("Error() = %s, attendu %s", err.Error(), expected)
	}
}

func TestAppError_Unwrap(t *testing.T) {
	cause := errors.New("db down")
	err := NewInternal("Erreur critique", cause)

	unwrapped := errors.Unwrap(err)
	if unwrapped != cause {
		t.Error("Unwrap devrait retourner la cause")
	}
}