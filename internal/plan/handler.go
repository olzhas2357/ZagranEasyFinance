package plan

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Dominic-Talgatto/go-project/internal/middleware"
	"github.com/go-chi/chi/v5"
)

// writeServiceError picks 400 for validation/business-rule errors and 500 for
// everything else (infrastructure failures like a database error), instead of
// collapsing every error into 400 and hiding real server-side failures.
func writeServiceError(w http.ResponseWriter, err error) {
	if IsValidationError(err) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

// Handler handles HTTP requests for plans
type Handler struct {
	service Service
}

// NewHandler creates a new plan handler
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers all plan routes
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/", h.CreatePlan)
	r.Get("/", h.GetPlans)
	r.Get("/summary/{month}", h.GetPlanSummary)
	r.Get("/{id}", h.GetPlan)
	r.Patch("/{id}", h.UpdatePlan)
	r.Delete("/{id}", h.DeletePlan)
}

// CreatePlan creates a new plan
func (h *Handler) CreatePlan(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req CreatePlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	plan, err := h.service.CreatePlan(r.Context(), userID, &req)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(plan)
}

// GetPlans retrieves all plans for the current user with filtering
func (h *Handler) GetPlans(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse query parameters
	month := r.URL.Query().Get("month")
	planType := r.URL.Query().Get("type")
	category := r.URL.Query().Get("category")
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

	filter := &PlanFilter{
		Limit:  limit,
		Offset: offset,
	}

	if month != "" {
		if parsedMonth, err := time.Parse("2006-01-02", month); err == nil {
			filter.Month = &parsedMonth
		}
	}

	if planType != "" {
		t := PlanType(planType)
		filter.Type = &t
	}

	if category != "" {
		filter.Category = &category
	}

	plans, err := h.service.GetPlans(r.Context(), userID, filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if plans == nil {
		plans = []*PlanResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(plans)
}

// GetPlan retrieves a single plan by ID
func (h *Handler) GetPlan(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid plan ID", http.StatusBadRequest)
		return
	}

	plan, err := h.service.GetPlan(r.Context(), userID, id)
	if err != nil {
		if IsValidationError(err) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(plan)
}

// UpdatePlan updates an existing plan
func (h *Handler) UpdatePlan(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid plan ID", http.StatusBadRequest)
		return
	}

	var req UpdatePlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	plan, err := h.service.UpdatePlan(r.Context(), userID, id, &req)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(plan)
}

// DeletePlan deletes a plan
func (h *Handler) DeletePlan(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid plan ID", http.StatusBadRequest)
		return
	}

	if err := h.service.DeletePlan(r.Context(), userID, id); err != nil {
		writeServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetPlanSummary retrieves aggregated plan data for a specific month
func (h *Handler) GetPlanSummary(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	monthStr := chi.URLParam(r, "month")
	month, err := time.Parse("2006-01-02", monthStr)
	if err != nil {
		// Try parsing as YYYY-MM
		month, err = time.Parse("2006-01", monthStr)
		if err != nil {
			http.Error(w, "Invalid month format (use YYYY-MM-DD or YYYY-MM)", http.StatusBadRequest)
			return
		}
	}

	summary, err := h.service.GetPlanSummary(r.Context(), userID, month)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}
