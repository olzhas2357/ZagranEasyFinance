package salary

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Dominic-Talgatto/go-project/internal/middleware"
	"github.com/go-chi/chi/v5"
)

// Handler handles HTTP requests for salaries
type Handler struct {
	service Service
}

// NewHandler creates a new salary handler
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers all salary routes
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/", h.CreateSalary)
	r.Get("/", h.GetSalaries)
	r.Post("/calculate", h.CalculateMonthlySalaries)
	r.Get("/report", h.GetMonthlySalaryReport)
	r.Get("/{id}", h.GetSalary)
	r.Patch("/{id}", h.UpdateSalary)
	r.Delete("/{id}", h.DeleteSalary)
	r.Patch("/{id}/approve", h.ApproveSalary)
	r.Patch("/{id}/pay", h.MarkAsPaid)
}

// parseMonth parses a "2026-01" or RFC3339 month value from a query param or JSON field
func parseMonth(value string) (time.Time, error) {
	if t, err := time.Parse("2006-01", value); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, value)
}

// CreateSalary creates a new salary record
func (h *Handler) CreateSalary(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req CreateSalaryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	salary, err := h.service.CreateSalary(r.Context(), userID, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(salary)
}

// GetSalaries retrieves all salary records for the current user
func (h *Handler) GetSalaries(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	filter := &SalaryFilter{
		Status: SalaryStatus(r.URL.Query().Get("status")),
		Limit:  100,
		Offset: 0,
	}

	if m := r.URL.Query().Get("month"); m != "" {
		if month, err := parseMonth(m); err == nil {
			filter.Month = &month
		} else {
			http.Error(w, "Invalid month", http.StatusBadRequest)
			return
		}
	}

	if e := r.URL.Query().Get("employee_id"); e != "" {
		if employeeID, err := strconv.Atoi(e); err == nil {
			filter.EmployeeID = employeeID
		}
	}

	if l := r.URL.Query().Get("limit"); l != "" {
		if parsedLimit, err := strconv.Atoi(l); err == nil {
			filter.Limit = parsedLimit
		}
	}

	if o := r.URL.Query().Get("offset"); o != "" {
		if parsedOffset, err := strconv.Atoi(o); err == nil {
			filter.Offset = parsedOffset
		}
	}

	salaries, err := h.service.GetSalaries(r.Context(), userID, filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if salaries == nil {
		salaries = []*SalaryResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(salaries)
}

// GetSalary retrieves a single salary record by ID
func (h *Handler) GetSalary(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid salary ID", http.StatusBadRequest)
		return
	}

	salary, err := h.service.GetSalary(r.Context(), userID, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(salary)
}

// UpdateSalary updates an existing salary record
func (h *Handler) UpdateSalary(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid salary ID", http.StatusBadRequest)
		return
	}

	var req UpdateSalaryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	salary, err := h.service.UpdateSalary(r.Context(), userID, id, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(salary)
}

// DeleteSalary deletes a salary record
func (h *Handler) DeleteSalary(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid salary ID", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteSalary(r.Context(), userID, id); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// CalculateMonthlySalaries computes salaries for all (or specified) employees for a month
func (h *Handler) CalculateMonthlySalaries(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req CalculateSalaryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Month.Time().IsZero() {
		http.Error(w, "month is required", http.StatusBadRequest)
		return
	}

	salaries, err := h.service.CalculateMonthlySalaries(r.Context(), userID, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(salaries)
}

// ApproveSalary marks a salary record as approved
func (h *Handler) ApproveSalary(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid salary ID", http.StatusBadRequest)
		return
	}

	salary, err := h.service.ApproveSalary(r.Context(), userID, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(salary)
}

// MarkAsPaid marks a salary record as paid
func (h *Handler) MarkAsPaid(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid salary ID", http.StatusBadRequest)
		return
	}

	salary, err := h.service.MarkAsPaid(r.Context(), userID, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(salary)
}

// GetMonthlySalaryReport returns a summary report for a given month
func (h *Handler) GetMonthlySalaryReport(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	m := r.URL.Query().Get("month")
	if m == "" {
		http.Error(w, "month query parameter is required", http.StatusBadRequest)
		return
	}

	month, err := parseMonth(m)
	if err != nil {
		http.Error(w, "Invalid month", http.StatusBadRequest)
		return
	}

	report, err := h.service.GetMonthlySalaryReport(r.Context(), userID, month)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(report)
}
