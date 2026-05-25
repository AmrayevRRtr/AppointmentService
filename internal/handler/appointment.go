package handler

import (
	"net/http"

	"QuickSlot/internal/httputil"
	"QuickSlot/internal/middleware"
	"QuickSlot/internal/service"
)

type AppointmentHandler struct {
	service *service.AppointmentService
}

func NewAppointmentHandler(s *service.AppointmentService) *AppointmentHandler {
	return &AppointmentHandler{service: s}
}

type bookRequest struct {
	SlotID int64 `json:"slot_id"`
}

func (h *AppointmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.UserContextKey).(int64)

	var req bookRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteValidationError(w, "invalid JSON body",
			httputil.FieldError{Field: "body", Message: err.Error()})
		return
	}
	if req.SlotID <= 0 {
		httputil.WriteValidationError(w, "validation failed",
			httputil.FieldError{Field: "slot_id", Message: "must be a positive integer"})
		return
	}

	appointment, err := h.service.BookSlot(ctx, userID, req.SlotID)
	if err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, appointment)
}

func (h *AppointmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.UserContextKey).(int64)

	appointmentID, details := httputil.PathID(r, "id")
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	if err := h.service.CancelBooking(ctx, userID, appointmentID); err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"cancelled": true})
}

func (h *AppointmentHandler) ListHistory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.UserContextKey).(int64)

	from, fromErrs := httputil.ParseOptionalTimeQuery("from", r.URL.Query().Get("from"))
	to, toErrs := httputil.ParseOptionalTimeQuery("to", r.URL.Query().Get("to"))
	if merged := httputil.MergeFields(fromErrs, toErrs); len(merged) > 0 {
		httputil.WriteValidationError(w, "validation failed", merged...)
		return
	}

	items, err := h.service.GetUserHistory(ctx, userID, from, to)
	if err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}
