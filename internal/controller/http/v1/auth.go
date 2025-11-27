package v1

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *V1) Auth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		errorAndLog(w, fmt.Errorf("missing id"), http.StatusBadRequest)
		return
	}
	account, err := h.authService.GetAccessToken(ctx, id)
	if err != nil {
		errorAndLog(w, err, http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(account); err != nil {
		errorAndLog(w, fmt.Errorf("encode error, %w", err), http.StatusInternalServerError)
		return
	}
}

func (h *V1) UpdateToken(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		errorAndLog(w, fmt.Errorf("missing id"), http.StatusBadRequest)
		return
	}
	account, err := h.authService.UpdateToken(ctx, id)
	if err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(account); err != nil {
		errorAndLog(w, fmt.Errorf("encode error, %w", err), http.StatusInternalServerError)
		return
	}
}

func (h *V1) GetAuthURL(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		errorAndLog(w, fmt.Errorf("missing id"), http.StatusBadRequest)
	}
	url, err := h.authService.GetAuthURL(ctx, id)
	if err != nil {
		log.Printf("get auth url error: %v", err)
		errorAndLog(w, err, http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write([]byte(url))
	if err != nil {
		log.Printf("write response error: %v", err)
		errorAndLog(w, fmt.Errorf("write response error: %w", err), http.StatusInternalServerError)
	}
}

func (h *V1) ProcessAuthCallback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	keys := []string{"code", "state", "referer", "platform", "client_id"}
	values, err := parseParameters(r, keys)
	if err != nil {
		errorAndLog(w, err, http.StatusBadRequest)
		return
	}

	err = h.authService.ProcessCallback(ctx, values[0], values[1], values[4])
	if err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
