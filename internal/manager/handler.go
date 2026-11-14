package manager

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Dominic-Talgatto/go-project/internal/middleware"
	"github.com/go-chi/chi/v5"
)

type Handler struct{ service Service }

func NewHandler(service Service) *Handler { return &Handler{service: service} }

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/", h.Create)
	r.Get("/", h.List)
	r.Get("/salary-report", h.GetSalaryReport)
	r.Get("/payment-summary", h.GetPaymentSummary)
	r.Get("/notifications", h.GetNotifications)
	r.Get("/plans", h.GetMonthlyPlans)
	r.Put("/plans/{id}", h.UpdateMonthlyPlan)
	r.Get("/activity", h.GetDailyActivities)
	r.Put("/activity/{id}", h.UpsertDailyActivity)
	r.Get("/plan-weights", h.GetKPIWeights)
	r.Put("/plan-weights", h.UpdateKPIWeights)
	r.Patch("/notifications/{notificationID}/read", h.MarkNotificationRead)
	r.Get("/{id}", h.Get)
	r.Get("/{id}/salary-report", h.GetManagerSalaryReport)
	r.Patch("/{id}", h.Update)
	r.Patch("/{id}/deactivate", h.Deactivate)
}

func (h *Handler) GetMonthlyPlans(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", 401)
		return
	}
	month, err := time.Parse("2006-01", r.URL.Query().Get("month"))
	if err != nil {
		http.Error(w, "month must be YYYY-MM", 400)
		return
	}
	filter, err := h.managerFilter(r, uid)
	if err != nil {
		http.Error(w, err.Error(), 403)
		return
	}
	items, err := h.service.GetMonthlyPlans(r.Context(), uid, filter, month)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, items)
}

func (h *Handler) GetDailyActivities(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	date, err := time.Parse("2006-01-02", r.URL.Query().Get("date"))
	if err != nil {
		http.Error(w, "date must be YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	filter, err := h.managerFilter(r, uid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	items, err := h.service.GetDailyActivities(r.Context(), uid, filter, date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, items)
}

func (h *Handler) UpsertDailyActivity(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid manager ID", http.StatusBadRequest)
		return
	}
	if middleware.GetRole(r.Context()) == "manager" {
		filter, resolveErr := h.managerFilter(r, uid)
		if resolveErr != nil {
			http.Error(w, resolveErr.Error(), http.StatusForbidden)
			return
		}
		if filter == nil || *filter != id {
			http.Error(w, "access denied", http.StatusForbidden)
			return
		}
	}
	var req UpsertDailyActivityRequest
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	role := middleware.GetRole(r.Context())
	if req.NewLeads != nil && role != "manager" && !middleware.CanAssignManagerLeads(role) {
		http.Error(w, "only a director or authorized sales lead can record assigned new leads", http.StatusForbidden)
		return
	}
	if err := h.service.UpsertDailyActivity(r.Context(), uid, id, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) UpdateMonthlyPlan(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", 401)
		return
	}
	if middleware.GetRole(r.Context()) == "manager" {
		http.Error(w, "only a manager with plan-editing permission can update plans", http.StatusForbidden)
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid manager ID", 400)
		return
	}
	var req UpdateMonthlyPlanRequest
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "Invalid request body", 400)
		return
	}
	if err := h.service.UpdateMonthlyPlan(r.Context(), uid, id, &req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetKPIWeights(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	weights, err := h.service.GetKPIWeights(r.Context(), uid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, weights)
}

func (h *Handler) UpdateKPIWeights(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	if !middleware.CanEditManagerKPIWeights(middleware.GetRole(r.Context())) {
		http.Error(w, "access denied", http.StatusForbidden)
		return
	}
	var weights ManagerKPIWeights
	if json.NewDecoder(r.Body).Decode(&weights) != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if err := h.service.UpdateKPIWeights(r.Context(), uid, &weights); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetPaymentSummary(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", 401)
		return
	}
	filter, err := h.managerFilter(r, uid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	items, err := h.service.GetPaymentSummary(r.Context(), uid, filter)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, items)
}

func (h *Handler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", 401)
		return
	}
	filter, err := h.managerFilter(r, uid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	if filter == nil {
		if raw := r.URL.Query().Get("manager_id"); raw != "" {
			id, err := strconv.Atoi(raw)
			if err != nil {
				http.Error(w, "Invalid manager ID", 400)
				return
			}
			filter = &id
		}
	}
	items, err := h.service.GetNotifications(r.Context(), uid, filter)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, items)
}

func (h *Handler) MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", 401)
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "notificationID"))
	if err != nil {
		http.Error(w, "Invalid notification ID", 400)
		return
	}
	filter, resolveErr := h.managerFilter(r, uid)
	if resolveErr != nil {
		http.Error(w, resolveErr.Error(), http.StatusForbidden)
		return
	}
	if filter != nil {
		items, listErr := h.service.GetNotifications(r.Context(), uid, filter)
		if listErr != nil {
			http.Error(w, listErr.Error(), http.StatusInternalServerError)
			return
		}
		allowed := false
		for _, item := range items {
			if item.ID == id {
				allowed = true
				break
			}
		}
		if !allowed {
			http.Error(w, "access denied", http.StatusForbidden)
			return
		}
	}
	if err := h.service.MarkNotificationRead(r.Context(), uid, id); err != nil {
		http.Error(w, err.Error(), 404)
		return
	}
	w.WriteHeader(204)
}

func userID(r *http.Request) (int, bool) {
	id := middleware.GetAccountID(r.Context())
	return id, id != 0
}
func managerID(r *http.Request) (int, error) { return strconv.Atoi(chi.URLParam(r, "id")) }
func writeJSON(w http.ResponseWriter, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(value)
}

func (h *Handler) managerFilter(r *http.Request, accountID int) (*int, error) {
	if middleware.GetRole(r.Context()) != "manager" {
		return nil, nil
	}
	m, err := h.service.ResolveByLoginUser(r.Context(), accountID, middleware.GetUserID(r.Context()))
	if err != nil {
		return nil, err
	}
	return &m.ID, nil
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	var req CreateManagerRequest
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if req.FixedSalary != 0 && !middleware.CanEditFixedSalary(middleware.GetRole(r.Context())) {
		http.Error(w, "only the director or administrator can set fixed salary", http.StatusForbidden)
		return
	}
	if req.CommissionPercentDefault != 0 && !middleware.CanEditManagerCommission(middleware.GetRole(r.Context())) {
		http.Error(w, "only the director or administrator can set manager commission", http.StatusForbidden)
		return
	}
	m, err := h.service.Create(r.Context(), uid, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	writeJSON(w, m)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	activeOnly := r.URL.Query().Get("active") != "false"
	if middleware.GetRole(r.Context()) == "manager" {
		m, err := h.service.ResolveByLoginUser(r.Context(), uid, middleware.GetUserID(r.Context()))
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		writeJSON(w, []*Manager{m})
		return
	}
	items, err := h.service.List(r.Context(), uid, activeOnly)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, items)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id, err := managerID(r)
	if err != nil {
		http.Error(w, "Invalid manager ID", http.StatusBadRequest)
		return
	}
	if filter, resolveErr := h.managerFilter(r, uid); resolveErr != nil || (filter != nil && *filter != id) {
		http.Error(w, "access denied", http.StatusForbidden)
		return
	}
	m, err := h.service.Get(r.Context(), uid, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	writeJSON(w, m)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id, err := managerID(r)
	if err != nil {
		http.Error(w, "Invalid manager ID", http.StatusBadRequest)
		return
	}
	var req UpdateManagerRequest
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if req.FixedSalary != nil && !middleware.CanEditFixedSalary(middleware.GetRole(r.Context())) {
		http.Error(w, "only the director or administrator can change fixed salary", http.StatusForbidden)
		return
	}
	if req.CommissionPercentDefault != nil && !middleware.CanEditManagerCommission(middleware.GetRole(r.Context())) {
		http.Error(w, "only the director or administrator can change manager commission", http.StatusForbidden)
		return
	}
	m, err := h.service.Update(r.Context(), uid, id, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, m)
}

func (h *Handler) Deactivate(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id, err := managerID(r)
	if err != nil {
		http.Error(w, "Invalid manager ID", http.StatusBadRequest)
		return
	}
	m, err := h.service.Deactivate(r.Context(), uid, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, m)
}

func (h *Handler) GetSalaryReport(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	filter, err := h.managerFilter(r, uid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	report, err := h.service.GetSalaryReport(r.Context(), uid, filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, report)
}

func (h *Handler) GetManagerSalaryReport(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id, err := managerID(r)
	if err != nil {
		http.Error(w, "Invalid manager ID", http.StatusBadRequest)
		return
	}
	if filter, resolveErr := h.managerFilter(r, uid); resolveErr != nil || (filter != nil && *filter != id) {
		http.Error(w, "access denied", http.StatusForbidden)
		return
	}
	report, err := h.service.GetSalaryReport(r.Context(), uid, &id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if len(report) == 0 {
		http.Error(w, "manager not found", http.StatusNotFound)
		return
	}
	writeJSON(w, report[0])
}
