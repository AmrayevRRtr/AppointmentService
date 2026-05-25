package handler

import (
	"net/http"

	"QuickSlot/internal/httputil"
	"QuickSlot/internal/service"
	"QuickSlot/pkg/auth"
)

type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(service *service.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteValidationError(w, "invalid JSON body",
			httputil.FieldError{Field: "body", Message: err.Error()})
		return
	}

	if details := httputil.MergeFields(
		httputil.ValidateEmail(req.Email),
		httputil.ValidatePassword(req.Password),
	); len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	id, err := h.service.Register(req.Email, req.Password)
	if err != nil {
		httputil.WriteServiceError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"user_id": id})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteValidationError(w, "invalid JSON body",
			httputil.FieldError{Field: "body", Message: err.Error()})
		return
	}

	if details := httputil.MergeFields(
		httputil.ValidateEmail(req.Email),
		httputil.ValidatePassword(req.Password),
	); len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	user, err := h.service.Login(req.Email, req.Password)
	if err != nil {
		httputil.WriteServiceError(w, err)
		return
	}

	token, err := auth.GenerateToken(user.ID, user.Role)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, httputil.CodeInternal, "could not issue token")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"token": token})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"status": "authenticated"})
}
