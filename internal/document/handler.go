package document

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Dominic-Talgatto/go-project/internal/middleware"
	"github.com/go-chi/chi/v5"
)

// Handler handles HTTP requests for documents
type Handler struct {
	service  Service
	resolver ManagerResolver
}

// ManagerResolver maps a login account to the manager profile ID
type ManagerResolver func(ctx context.Context, accountID, loginUserID int) (int, error)

// NewHandler creates a new document handler
func NewHandler(service Service, resolver ManagerResolver) *Handler {
	return &Handler{service: service, resolver: resolver}
}

// managerScope returns the manager profile ID for users with the manager role.
// Managers are limited to contracts of their own clients; other roles get 0.
func (h *Handler) managerScope(w http.ResponseWriter, r *http.Request, accountID int) (int, bool) {
	if middleware.GetRole(r.Context()) != "manager" {
		return 0, true
	}
	managerID, err := h.resolver(r.Context(), accountID, middleware.GetUserID(r.Context()))
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return 0, false
	}
	return managerID, true
}

// authorizeDocument rejects managers accessing anything but contracts of their own clients
func (h *Handler) authorizeDocument(w http.ResponseWriter, r *http.Request, accountID, managerID, docID int) bool {
	if managerID == 0 {
		return true
	}
	if err := h.service.ManagerCanAccess(r.Context(), accountID, managerID, docID); err != nil {
		if IsValidationError(err) {
			http.Error(w, err.Error(), http.StatusForbidden)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return false
	}
	return true
}

// writeServiceError picks 400 for validation/business-rule errors and 500 for
// everything else (infrastructure failures like a database or filesystem error).
func writeServiceError(w http.ResponseWriter, err error) {
	if IsValidationError(err) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func writeForbiddenOrError(w http.ResponseWriter, err error) {
	if IsValidationError(err) {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

// RegisterRoutes registers all document routes
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/", h.CreateDocument)
	r.Get("/", h.GetDocuments)
	r.Get("/{id}", h.GetDocument)
	r.Patch("/{id}", h.UpdateDocument)
	r.Delete("/{id}", h.DeleteDocument)
	r.Post("/{id}/file", h.AttachFile)
	r.Get("/{id}/download", h.DownloadDocument)
}

// CreateDocument creates a new document record
func (h *Handler) CreateDocument(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req CreateDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	managerID, ok := h.managerScope(w, r, userID)
	if !ok {
		return
	}
	if managerID != 0 {
		if req.Type != TypeContract {
			http.Error(w, "managers can only upload contracts", http.StatusForbidden)
			return
		}
		if err := h.service.ManagerOwnsClient(r.Context(), userID, managerID, req.ClientID); err != nil {
			writeForbiddenOrError(w, err)
			return
		}
	}

	doc, err := h.service.CreateDocument(r.Context(), userID, &req)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(doc)
}

// GetDocuments lists documents for the current user with filtering
func (h *Handler) GetDocuments(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	filter := &DocumentFilter{
		Type:   DocumentType(r.URL.Query().Get("type")),
		Status: DocumentStatus(r.URL.Query().Get("status")),
		Limit:  100,
		Offset: 0,
	}

	if c := r.URL.Query().Get("client_id"); c != "" {
		if clientID, err := strconv.Atoi(c); err == nil {
			filter.ClientID = clientID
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

	managerID, ok := h.managerScope(w, r, userID)
	if !ok {
		return
	}
	if managerID != 0 {
		filter.ManagerID = managerID
		filter.Type = TypeContract
	}

	documents, err := h.service.GetDocuments(r.Context(), userID, filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if documents == nil {
		documents = []*DocumentResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(documents)
}

// GetDocument retrieves a single document by ID
func (h *Handler) GetDocument(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	managerID, ok := h.managerScope(w, r, userID)
	if !ok || !h.authorizeDocument(w, r, userID, managerID, id) {
		return
	}

	doc, err := h.service.GetDocument(r.Context(), userID, id)
	if err != nil {
		if IsValidationError(err) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(doc)
}

// UpdateDocument updates an existing document
func (h *Handler) UpdateDocument(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	var req UpdateDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	managerID, ok := h.managerScope(w, r, userID)
	if !ok || !h.authorizeDocument(w, r, userID, managerID, id) {
		return
	}
	if managerID != 0 {
		if req.Status != nil || (req.Type != nil && *req.Type != TypeContract) {
			http.Error(w, "managers cannot change document status or type", http.StatusForbidden)
			return
		}
	}

	doc, err := h.service.UpdateDocument(r.Context(), userID, id, &req)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(doc)
}

// DeleteDocument deletes a document and its attached file, if any
func (h *Handler) DeleteDocument(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	if managerID, ok := h.managerScope(w, r, userID); !ok {
		return
	} else if managerID != 0 {
		http.Error(w, "managers cannot delete documents", http.StatusForbidden)
		return
	}

	if err := h.service.DeleteDocument(r.Context(), userID, id); err != nil {
		writeServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// AttachFile handles a multipart file upload (PDF/scan) attached to a document
func (h *Handler) AttachFile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	managerID, ok := h.managerScope(w, r, userID)
	if !ok || !h.authorizeDocument(w, r, userID, managerID, id) {
		return
	}

	if err := r.ParseMultipartForm(MaxFileSize); err != nil {
		http.Error(w, "Invalid multipart form or file too large", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file field is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	doc, err := h.service.AttachFile(r.Context(), userID, id, header, file)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(doc)
}

// DownloadDocument streams the attached file back to the client
func (h *Handler) DownloadDocument(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetAccountID(r.Context())
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	managerID, ok := h.managerScope(w, r, userID)
	if !ok || !h.authorizeDocument(w, r, userID, managerID, id) {
		return
	}

	record, f, err := h.service.OpenDocumentFile(r.Context(), userID, id)
	if err != nil {
		if IsValidationError(err) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", *record.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, *record.FileName))
	http.ServeContent(w, r, *record.FileName, record.UpdatedAt, f)
}
