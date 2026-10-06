package monthclosure

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Dominic-Talgatto/go-project/internal/middleware"
	"github.com/go-chi/chi/v5"
)

// Handler handles HTTP requests for month closures
type Handler struct {
	service Service
}

// NewHandler creates a new month closure handler
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers all month closure routes
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/", h.CreateMonthClosure)
	r.Get("/", h.GetMonthClosures)
	r.Get("/closed", h.GetClosedMonths)
	r.Get("/readiness", h.GetMonthReadiness)
	r.Post("/close-period", h.ClosePeriod)
	r.Get("/{id}", h.GetMonthClosure)
	r.Patch("/{id}", h.UpdateMonthClosure)
	r.Post("/{id}/close", h.CloseMonth)
	r.Delete("/{id}", h.DeleteMonthClosure)
}

func (h *Handler) GetMonthReadiness(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	month, err := time.Parse("2006-01", r.URL.Query().Get("month"))
	if err != nil {
		http.Error(w, "month must be in format YYYY-MM", http.StatusBadRequest)
		return
	}
	readiness, err := h.service.GetMonthReadiness(r.Context(), userID, month)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(readiness)
}

func (h *Handler) ClosePeriod(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	var req ClosePeriodRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	mc, err := h.service.ClosePeriod(r.Context(), userID, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(mc)
}

// CreateMonthClosure creates a new month closure
func (h *Handler) CreateMonthClosure(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req CreateMonthClosureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	mc, err := h.service.CreateMonthClosure(r.Context(), userID, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(mc)
}

// GetMonthClosures retrieves all month closures for the current user
func (h *Handler) GetMonthClosures(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse query parameters
	year := r.URL.Query().Get("year")
	status := r.URL.Query().Get("status")
	limit := 100
	offset := 0

	if l := r.URL.Query().Get("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil {
			limit = parsedLimit
		}
	}

	if o := r.URL.Query().Get("offset"); o != "" {
		if parsedOffset, err := strconv.Atoi(o); err == nil {
			offset = parsedOffset
		}
	}

	filter := &MonthClosureFilter{
		Limit:  limit,
		Offset: offset,
	}

	if year != "" {
		if y, err := strconv.Atoi(year); err == nil {
			filter.Year = &y
		}
	}

	if status != "" {
		filter.Status = &status
	}

	mcs, err := h.service.GetMonthClosures(r.Context(), userID, filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if mcs == nil {
		mcs = []*MonthClosureResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(mcs)
}

// GetMonthClosure retrieves a single month closure by ID
func (h *Handler) GetMonthClosure(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid month closure ID", http.StatusBadRequest)
		return
	}

	mc, err := h.service.GetMonthClosure(r.Context(), userID, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(mc)
}

// UpdateMonthClosure updates an existing month closure
func (h *Handler) UpdateMonthClosure(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid month closure ID", http.StatusBadRequest)
		return
	}

	var req UpdateMonthClosureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	mc, err := h.service.UpdateMonthClosure(r.Context(), userID, id, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(mc)
}

// CloseMonth closes a month (sets status to closed)
func (h *Handler) CloseMonth(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid month closure ID", http.StatusBadRequest)
		return
	}

	var req CloseMonthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	mc, err := h.service.CloseMonth(r.Context(), userID, id, req.Notes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(mc)
}

// DeleteMonthClosure deletes a month closure (only in draft status)
func (h *Handler) DeleteMonthClosure(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid month closure ID", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteMonthClosure(r.Context(), userID, id); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetClosedMonths retrieves closed months
func (h *Handler) GetClosedMonths(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var year *int
	if y := r.URL.Query().Get("year"); y != "" {
		if parsedYear, err := strconv.Atoi(y); err == nil {
			year = &parsedYear
		}
	}

	mcs, err := h.service.GetClosedMonths(r.Context(), userID, year)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if mcs == nil {
		mcs = []*MonthClosureResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(mcs)
}
