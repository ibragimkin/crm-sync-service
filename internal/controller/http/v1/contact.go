package v1

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *V1) GetAllContacts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}
	contacts, err := h.contactService.GetAllContacts(ctx, id)
	if err != nil {
		http.Error(w, "error getting contacts", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(contacts); err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}

}
