package employee

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Dominic-Talgatto/go-project/internal/middleware"
	"github.com/go-chi/chi/v5"
)

// Handler handles HTTP requests for employees
type Handler struct {
	service Service
}

// NewHandler creates a new employee handler
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers all employee routes
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/", h.CreateEmployee)
	r.Get("/", h.GetEmployees)
	r.Get("/{id}", h.GetEmployee)
	r.Patch("/{id}", h.UpdateEmployee)
	r.Delete("/{id}", h.DeleteEmployee)
}

// CreateEmployee creates a new employee
func (h *Handler) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req CreateEmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req.DefaultSalary != 0 && !middleware.CanEditFixedSalary(middleware.GetRole(r.Context())) {
		http.Error(w, "only the director or administrator can set fixed salary", http.StatusForbidden)
		return
	}

	employee, err := h.service.CreateEmployee(r.Context(), userID, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(employee)
}

// GetEmployees retrieves all employees for the current user
func (h *Handler) GetEmployees(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	status := r.URL.Query().Get("status")
	role := r.URL.Query().Get("role")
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

	filter := &EmployeeFilter{
		Status: EmployeeStatus(status),
		Role:   EmployeeRole(role),
		Limit:  limit,
		Offset: offset,
	}

	employees, err := h.service.GetEmployees(r.Context(), userID, filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if employees == nil {
		employees = []*EmployeeResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(employees)
}

// GetEmployee retrieves a single employee by ID
func (h *Handler) GetEmployee(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid employee ID", http.StatusBadRequest)
		return
	}

	employee, err := h.service.GetEmployee(r.Context(), userID, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(employee)
}

// UpdateEmployee updates an existing employee
func (h *Handler) UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid employee ID", http.StatusBadRequest)
		return
	}

	var req UpdateEmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if req.DefaultSalary != nil && !middleware.CanEditFixedSalary(middleware.GetRole(r.Context())) {
		http.Error(w, "only the director or administrator can change fixed salary", http.StatusForbidden)
		return
	}

	employee, err := h.service.UpdateEmployee(r.Context(), userID, id, &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(employee)
}

// DeleteEmployee deletes an employee
func (h *Handler) DeleteEmployee(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid employee ID", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteEmployee(r.Context(), userID, id); err != nil {
		switch {
		case errors.Is(err, ErrEmployeeNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, ErrManagerHasCommissions):
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			http.Error(w, err.Error(), http.StatusBadRequest)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
