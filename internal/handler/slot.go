package handler

import (
	"net/http"

	"QuickSlot/internal/httputil"
	"QuickSlot/internal/service"
)

type SlotHandler struct {
	service *service.SlotService
}

func NewSlotHandler(s *service.SlotService) *SlotHandler {
	return &SlotHandler{service: s}
}

type generateSlotsRequest struct {
	Date      string `json:"date"`
	StartHour int    `json:"start_hour"`
	EndHour   int    `json:"end_hour"`
	Duration  int    `json:"duration"`
}

func (h *SlotHandler) Generate(w http.ResponseWriter, r *http.Request) {
	employeeID, pathDetails := httputil.PathID(r, "id")
	if len(pathDetails) > 0 {
		httputil.WriteValidationError(w, "validation failed", pathDetails...)
		return
	}

	var req generateSlotsRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteValidationError(w, "invalid JSON body",
			httputil.FieldError{Field: "body", Message: err.Error()})
		return
	}

	input, details := httputil.ValidateSlotGenerate(employeeID, req.Date, req.StartHour, req.EndHour, req.Duration)
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	if err := h.service.GenerateSlots(
		r.Context(),
		input.EmployeeID,
		input.Date,
		input.StartHour,
		input.EndHour,
		input.DurationMinutes,
	); err != nil {
		httputil.WriteServiceError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"message": "slots generated"})
}

func (h *SlotHandler) ListAvailable(w http.ResponseWriter, r *http.Request) {
	employeeID, details := httputil.PathID(r, "id")
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	from, fromErrs := httputil.ParseOptionalTimeQuery("from", r.URL.Query().Get("from"))
	to, toErrs := httputil.ParseOptionalTimeQuery("to", r.URL.Query().Get("to"))
	if merged := httputil.MergeFields(fromErrs, toErrs); len(merged) > 0 {
		httputil.WriteValidationError(w, "validation failed", merged...)
		return
	}

	slots, err := h.service.GetAvailableByEmployee(r.Context(), employeeID, from, to)
	if err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, slots)
}
