package v1

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"

	"github.com/go-chi/chi/v5"
)

func (h *V1) CreateIntegration(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var integration domain.Integration
	if err := json.NewDecoder(r.Body).Decode(&integration); err != nil {
		errorAndLog(w, fmt.Errorf("invalid body: %w", err), http.StatusBadRequest)
		return
	}

	if err := h.integrationService.CreateIntegration(ctx, &integration); err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(integration); err != nil {
		errorAndLog(w, fmt.Errorf("encode error: %w", err), http.StatusInternalServerError)
		return
	}
}

func (h *V1) GetIntegrationByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		errorAndLog(w, fmt.Errorf("missing id"), http.StatusBadRequest)
		return
	}

	integration, err := h.integrationService.GetIntegration(ctx, id)
	if err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(integration); err != nil {
		errorAndLog(w, fmt.Errorf("encode error: %w", err), http.StatusInternalServerError)
		return
	}
}

func (h *V1) UpdateIntegration(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		errorAndLog(w, fmt.Errorf("missing id"), http.StatusBadRequest)
		return
	}

	var integration domain.Integration
	if err := json.NewDecoder(r.Body).Decode(&integration); err != nil {
		errorAndLog(w, fmt.Errorf("invalid body: %w", err), http.StatusBadRequest)
		return
	}

	if integration.ID == "" {
		integration.ID = id
	}

	if err := h.integrationService.UpdateIntegration(ctx, &integration); err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(integration); err != nil {
		errorAndLog(w, fmt.Errorf("encode error: %w", err), http.StatusInternalServerError)
		return
	}
}

func (h *V1) DeleteIntegration(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		errorAndLog(w, fmt.Errorf("missing id"), http.StatusBadRequest)
		return
	}

	if err := h.integrationService.DeleteIntegration(ctx, id); err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *V1) GetIntegrationByAccountID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	accountID := chi.URLParam(r, "accountId")
	if accountID == "" {
		errorAndLog(w, fmt.Errorf("missing accountId"), http.StatusBadRequest)
		return
	}

	integrations, err := h.integrationService.GetByAccountId(ctx, accountID)
	if err != nil {
		errorAndLog(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(integrations); err != nil {
		errorAndLog(w, fmt.Errorf("encode error: %w", err), http.StatusInternalServerError)
		return
	}
}

func (h *V1) IntegrationTurnedOffHook(w http.ResponseWriter, r *http.Request) {
	builder := strings.Builder{}
	builder.WriteString("Got turned off hook request")
	keys := []string{"client_uuid", "account_id", "hook_reason"}
	values, err := parseParameters(r, keys)
	if err != nil {
		log.Println(err)
		return
	}
	for i, v := range values {
		builder.WriteString(fmt.Sprintf("\n %s: %s", keys[i], v))
	}
	log.Println(builder.String())
	w.WriteHeader(http.StatusOK)
}
