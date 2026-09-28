package dashboard

import (
	"encoding/json"
	"net/http"

	"github.com/Dominic-Talgatto/go-project/internal/middleware"
)

type Handler struct{ repo *Repository }

func NewHandler(repo *Repository) *Handler { return &Handler{repo: repo} }

func writeJSON(w http.ResponseWriter, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(value)
}

func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	value, err := h.repo.Summary(r.Context(), middleware.GetAccountID(r.Context()))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, value)
}
func (h *Handler) Breakdown(w http.ResponseWriter, r *http.Request) {
	value, err := h.repo.Breakdown(r.Context(), middleware.GetAccountID(r.Context()))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, value)
}
func (h *Handler) CashFlow(w http.ResponseWriter, r *http.Request) {
	value, err := h.repo.CashFlow(r.Context(), middleware.GetAccountID(r.Context()))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, value)
}

func (h *Handler) SalesPerformance(w http.ResponseWriter, r *http.Request) {
	value, err := h.repo.SalesPerformance(r.Context(), middleware.GetAccountID(r.Context()))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, value)
}
