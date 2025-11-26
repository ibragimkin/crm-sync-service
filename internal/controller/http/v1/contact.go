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
		errorAndLog(w, "missing id", http.StatusBadRequest)
		return
	}
	contacts, err := h.contactService.GetByAccountIdFromCRM(ctx, id)
	if err != nil {
		errorAndLog(w, "error getting contacts", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(contacts); err != nil {
		errorAndLog(w, "encode error", http.StatusInternalServerError)
		return
	}

}
