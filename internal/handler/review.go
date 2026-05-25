package handler

import (
	"net/http"

	"QuickSlot/internal/httputil"
	"QuickSlot/internal/middleware"
	"QuickSlot/internal/service"
)

type ReviewHandler struct {
	service *service.ReviewService
}

func NewReviewHandler(s *service.ReviewService) *ReviewHandler {
	return &ReviewHandler{service: s}
}

type createReviewRequest struct {
	Rating  int    `json:"rating"`
	Comment string `json:"comment"`
}

func (h *ReviewHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.UserContextKey).(int64)

	orgID, details := httputil.PathID(r, "orgId")
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	var req createReviewRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteValidationError(w, "invalid JSON body",
			httputil.FieldError{Field: "body", Message: err.Error()})
		return
	}
	if ratingErrs := httputil.ValidateRating(req.Rating); len(ratingErrs) > 0 {
		httputil.WriteValidationError(w, "validation failed", ratingErrs...)
		return
	}

	id, err := h.service.Create(ctx, userID, orgID, req.Rating, req.Comment)
	if err != nil {
		httputil.WriteServiceError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *ReviewHandler) ListByOrganization(w http.ResponseWriter, r *http.Request) {
	orgID, details := httputil.PathID(r, "orgId")
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	reviews, err := h.service.GetByOrganization(r.Context(), orgID)
	if err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, reviews)
}

func (h *ReviewHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value(middleware.UserContextKey).(int64)

	reviewID, details := httputil.PathID(r, "id")
	if len(details) > 0 {
		httputil.WriteValidationError(w, "validation failed", details...)
		return
	}

	if err := h.service.Delete(ctx, reviewID, userID); err != nil {
		httputil.WriteServiceError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}
