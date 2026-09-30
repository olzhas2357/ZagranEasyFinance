package payment

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Dominic-Talgatto/go-project/internal/middleware"
	"github.com/go-chi/chi/v5"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/upcoming", h.Upcoming)
	r.Get("/client/{clientID}", h.List)
	r.Get("/client/{clientID}/history", h.ListPayments)
	r.Post("/client/{clientID}", h.Create)
	r.Delete("/{id}", h.Delete)
	r.Post("/{id}/pay", h.Pay)
	r.Get("/receipts/{paymentID}", h.DownloadReceipt)
}

func (h *Handler) ListPayments(w http.ResponseWriter, r *http.Request) {
	id, err := intParam(r, "clientID")
	if err != nil {
		http.Error(w, "invalid client ID", 400)
		return
	}
	items, err := h.service.ListPayments(r.Context(), accountID(r), id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func accountID(r *http.Request) int                      { return middleware.GetAccountID(r.Context()) }
func intParam(r *http.Request, name string) (int, error) { return strconv.Atoi(chi.URLParam(r, name)) }

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	id, err := intParam(r, "clientID")
	if err != nil {
		http.Error(w, "invalid client ID", 400)
		return
	}
	items, err := h.service.List(r.Context(), accountID(r), id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}
func (h *Handler) Upcoming(w http.ResponseWriter, r *http.Request) {
	days := 3
	if value, err := strconv.Atoi(r.URL.Query().Get("days")); err == nil && value >= 0 && value <= 90 {
		days = value
	}
	items, err := h.service.Upcoming(r.Context(), accountID(r), days)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	clientID, err := intParam(r, "clientID")
	if err != nil {
		http.Error(w, "invalid client ID", 400)
		return
	}
	var req CreateInstallmentRequest
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "invalid body", 400)
		return
	}
	item, err := h.service.Create(r.Context(), accountID(r), clientID, req)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(item)
}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := intParam(r, "id")
	if err != nil {
		http.Error(w, "invalid installment ID", 400)
		return
	}
	if err := h.service.Delete(r.Context(), accountID(r), id); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	w.WriteHeader(204)
}
func (h *Handler) Pay(w http.ResponseWriter, r *http.Request) {
	id, err := intParam(r, "id")
	if err != nil {
		http.Error(w, "invalid installment ID", 400)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxReceiptSize+(1<<20))
	if r.ParseMultipartForm(MaxReceiptSize) != nil {
		http.Error(w, "invalid form or file too large", 400)
		return
	}
	amount, err := strconv.ParseFloat(r.FormValue("amount"), 64)
	if err != nil {
		http.Error(w, "invalid amount", 400)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "receipt is required", 400)
		return
	}
	defer file.Close()
	payment, err := h.service.Record(r.Context(), accountID(r), id, amount, r.FormValue("paid_at"), header, file)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(payment)
}
func (h *Handler) DownloadReceipt(w http.ResponseWriter, r *http.Request) {
	id, err := intParam(r, "paymentID")
	if err != nil {
		http.Error(w, "invalid payment ID", 400)
		return
	}
	receipt, file, err := h.service.OpenReceipt(r.Context(), accountID(r), id)
	if err != nil {
		http.Error(w, "receipt not found", 404)
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", receipt.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, receipt.FileName))
	http.ServeContent(w, r, receipt.FileName, time.Time{}, file)
}
