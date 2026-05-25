package handler

import (
	"net/http"

	"QuickSlot/internal/httputil"
	"QuickSlot/internal/model"
	"QuickSlot/internal/service"
)

type EmployeeHandler struct {
	service *service.EmployeeService
}

func NewEmployeeHandler(s *service.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{service: s}
}

type createEmployeeRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type updateEmployeeRequest struct {
	Name           *string `json:"name"`
	Email          *string `json:"email"`
	Phone          *string `json:"phone"`
	OrganizationID *int64  `json:"organization_id"`
}

func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	orgID, details := httputil.PathID(r, "orgId")
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	var req createEmployeeRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteValidationError(w, "invalid JSON body",
			httputil.FieldError{Field: "body", Message: err.Error()})
		return
	}

	var valDetails []httputil.FieldError
	valDetails = append(valDetails, httputil.ValidateNonEmptyString("name", req.Name)...)
	if req.Email == "" && req.Phone == "" {
		valDetails = append(valDetails,
			httputil.FieldError{Field: "email", Message: "email or phone is required"},
			httputil.FieldError{Field: "phone", Message: "email or phone is required"},
		)
	}
	if req.Email != "" {
		valDetails = append(valDetails, httputil.ValidateEmail(req.Email)...)
	}
	if len(valDetails) > 0 {
		httputil.WriteValidationError(w, "validation failed", valDetails...)
		return
	}

	emp := &model.Employee{
		Name:           req.Name,
		Email:          req.Email,
		Phone:          req.Phone,
		OrganizationID: orgID,
	}

	id, err := h.service.Create(r.Context(), emp)
	if err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *EmployeeHandler) ListByOrganization(w http.ResponseWriter, r *http.Request) {
	orgID, details := httputil.PathID(r, "orgId")
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	employees, err := h.service.GetByOrganization(r.Context(), orgID)
	if err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, employees)
}

func (h *EmployeeHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, details := httputil.PathID(r, "id")
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	emp, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, emp)
}

func (h *EmployeeHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, details := httputil.PathID(r, "id")
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	var req updateEmployeeRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteValidationError(w, "invalid JSON body",
			httputil.FieldError{Field: "body", Message: err.Error()})
		return
	}
	if req.Email != nil && *req.Email != "" {
		if fieldErrs := httputil.ValidateEmail(*req.Email); len(fieldErrs) > 0 {
			httputil.WriteValidationError(w, "validation failed", fieldErrs...)
			return
		}
	}

	update := &model.EmployeeUpdate{
		Name:           req.Name,
		Email:          req.Email,
		Phone:          req.Phone,
		OrganizationID: req.OrganizationID,
	}

	if err := h.service.Update(r.Context(), id, update); err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"updated": true})
}

func (h *EmployeeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, details := httputil.PathID(r, "id")
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}
