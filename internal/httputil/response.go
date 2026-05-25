package httputil

import (
	"encoding/json"
	"errors"
	"net/http"

	"QuickSlot/internal/repository"
)

// APIError is the unified error response body.
type APIError struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string        `json:"code"`
	Message string        `json:"message"`
	Details []FieldError  `json:"details,omitempty"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

const (
	CodeValidation   = "VALIDATION_ERROR"
	CodeUnauthorized = "UNAUTHORIZED"
	CodeForbidden    = "FORBIDDEN"
	CodeNotFound     = "NOT_FOUND"
	CodeConflict     = "CONFLICT"
	CodeInternal     = "INTERNAL_ERROR"
)

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteError(w http.ResponseWriter, status int, code, message string, details ...FieldError) {
	body := APIError{
		Error: ErrorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
	WriteJSON(w, status, body)
}

func WriteValidationError(w http.ResponseWriter, message string, details ...FieldError) {
	WriteError(w, http.StatusBadRequest, CodeValidation, message, details...)
}

// WriteServiceError maps known repository/service errors to HTTP status and JSON body.
func WriteServiceError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	switch {
	case errors.Is(err, repository.ErrConflict):
		WriteError(w, http.StatusConflict, CodeConflict, err.Error())
	case errors.Is(err, repository.ErrOrgNotFound),
		errors.Is(err, repository.ErrEmployeeNotFound),
		errors.Is(err, repository.ErrSlotNotFound),
		errors.Is(err, repository.ErrAppointmentNotFound),
		errors.Is(err, repository.ErrReviewNotFound):
		WriteError(w, http.StatusNotFound, CodeNotFound, err.Error())
	default:
		if msg := err.Error(); msg == "user not found" || msg == "invalid password" {
			WriteError(w, http.StatusUnauthorized, CodeUnauthorized, msg)
			return
		}
		if msg := err.Error(); msg == "organization does not exist or is deleted" {
			WriteError(w, http.StatusBadRequest, CodeValidation, msg)
			return
		}
		if msg := err.Error(); msg == "rating must be between 1 and 5" {
			WriteError(w, http.StatusBadRequest, CodeValidation, msg,
				FieldError{Field: "rating", Message: msg})
			return
		}
		WriteError(w, http.StatusInternalServerError, CodeInternal, "internal server error")
	}
}
