package handler

import (
	"net/http"

	"QuickSlot/internal/httputil"
	"QuickSlot/internal/middleware"
	"QuickSlot/internal/model"
	"QuickSlot/internal/service"
)

type OrganizationHandler struct {
	service *service.OrganizationService
}

func NewOrganizationHandler(s *service.OrganizationService) *OrganizationHandler {
	return &OrganizationHandler{service: s}
}

type createOrgRequest struct {
	Name string `json:"name"`
}

type updateOrgRequest struct {
	Name *string `json:"name"`
}

func (h *OrganizationHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.UserContextKey).(int64)

	var req createOrgRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteValidationError(w, "invalid JSON body",
			httputil.FieldError{Field: "body", Message: err.Error()})
		return
	}
	if details := httputil.ValidateNonEmptyString("name", req.Name); len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	id, err := h.service.Create(ctx, req.Name, userID)
	if err != nil {
		httputil.WriteServiceError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *OrganizationHandler) List(w http.ResponseWriter, r *http.Request) {
	orgs, err := h.service.GetAll(r.Context())
	if err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, orgs)
}

func (h *OrganizationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, details := httputil.PathID(r, "id")
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	org, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, org)
}

func (h *OrganizationHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, details := httputil.PathID(r, "id")
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	var req updateOrgRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteValidationError(w, "invalid JSON body",
			httputil.FieldError{Field: "body", Message: err.Error()})
		return
	}
	if req.Name == nil {
		httputil.WriteValidationError(w, "validation failed",
			httputil.FieldError{Field: "name", Message: "is required"})
		return
	}
	if fieldErrs := httputil.ValidateNonEmptyString("name", *req.Name); len(fieldErrs) > 0 {
		httputil.WriteValidationError(w, "validation failed", fieldErrs...)
		return
	}

	if err := h.service.Update(r.Context(), id, &model.OrganizationUpdate{Name: req.Name}); err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"updated": true})
}

func (h *OrganizationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, details := httputil.PathID(r, "id")
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}
