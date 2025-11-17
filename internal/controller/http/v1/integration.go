package v1

import (
	"account-service/internal/domain"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *V1) CreateIntegration(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var integ domain.Integration
	if err := json.NewDecoder(r.Body).Decode(&integ); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if err := h.i.CreateIntegration(ctx, &integ); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(integ); err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
}

func (h *V1) GetIntegrationByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	integ, err := h.i.GetIntegration(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if integ == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(integ); err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
}

func (h *V1) UpdateIntegration(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	var integ domain.Integration
	if err := json.NewDecoder(r.Body).Decode(&integ); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if integ.ID == "" {
		integ.ID = id
	}

	if err := h.i.UpdateIntegration(ctx, &integ); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(integ); err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
}

func (h *V1) DeleteIntegration(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	if err := h.i.DeleteIntegration(ctx, id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *V1) GetIntegrationByAccountID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	accountID := chi.URLParam(r, "accountId")
	if accountID == "" {
		http.Error(w, "missing accountId", http.StatusBadRequest)
		return
	}

	integrations, err := h.i.GetByAccountId(ctx, accountID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(integrations); err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
}
