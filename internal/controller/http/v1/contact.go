package v1

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *V1) GetAllContacts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		errorAndLog(w, fmt.Errorf("missing id"), http.StatusBadRequest)
		return
	}
	contacts, err := h.contactService.GetByAccountIdFromCRM(ctx, id)
	if err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(contacts); err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}

}
