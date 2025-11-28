package v1

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"github.com/go-chi/chi/v5"
)

func (h *V1) SendContactsToUnisenderFromCRM(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		errorAndLog(w, fmt.Errorf("missing id"), http.StatusBadRequest)
		return
	}
	err := h.syncService.SyncContactsToUnisenderFromCRM(ctx, id)
	if err != nil {
		errorAndLog(w, err, http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *V1) SyncContactsRequest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if id == "" {
		errorAndLog(w, fmt.Errorf("missing id"), http.StatusBadRequest)
		return
	}
	err := h.producerService.FullSyncContactsRequest(ctx, id)
	if err != nil {
		errorAndLog(w, err, http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusAccepted)

}

// ContactWebhook - обрабатывает вебхук от amocrm на все возможные изменения контактов в системе (создание, изменение, удаление)
func (h *V1) ContactWebhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	contact, op, err := parseRequest(r)
	if err != nil {
		errorAndLog(w, err, http.StatusBadRequest)
		return
	}
	switch op {
	case "add":
		err := h.producerService.ContactCreatedHook(ctx, contact)
		if err != nil {
			errorAndLog(w, fmt.Errorf("error processing ADD webhook: %w", err), http.StatusBadRequest)
			return
		}
	case "update":
		err := h.producerService.UpdateContactHook(ctx, contact)
		if err != nil {
			errorAndLog(w, fmt.Errorf("error processing %s hook: %w", op, err), http.StatusBadRequest)
			return
		}
	case "delete":
		contact.Deleted = true
		err := h.producerService.UpdateContactHook(ctx, contact)
		if err != nil {
			errorAndLog(w, fmt.Errorf("error processing %s hook: %w", op, err), http.StatusBadRequest)
			return
		}
	default:
		errorAndLog(w, fmt.Errorf("unknown operation: %s", op), http.StatusBadRequest)
		return
	}
	log.Printf("successful hook processing %s", op)
	w.WriteHeader(http.StatusAccepted)
}

func parseRequest(r *http.Request) (*domain.Contact, string, error) {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, "", fmt.Errorf("error reading body: %w", err)
	}
	r.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	defer r.Body.Close()

	// вебхуки отправляют данные в x-www-form-urlencoded
	values, err := url.ParseQuery(string(bodyBytes))
	if err != nil {
		return nil, "", fmt.Errorf("error parsing form-urlencoded: %w", err)
	}
	contact, op, err := MapContact(values)
	if err != nil {
		return nil, "", fmt.Errorf("error parsing form-urlencoded: %w", err)
	}
	return contact, op, nil
}

// detectContactsOp Определяет тип операции по ключам: add / update / delete
func detectContactsOp(v url.Values) string {
	ops := []string{"add", "update", "delete"}
	for _, op := range ops {
		prefix := fmt.Sprintf("contacts[%s][", op)
		for key := range v {
			if strings.HasPrefix(key, prefix) {
				return op
			}
		}
	}
	return ""
}

// extractEmail Вытаскивает email из custom_fields по коду EMAIL
func extractEmail(v url.Values, op string) string {
	prefix := fmt.Sprintf("contacts[%s][0][custom_fields]", op)

	for key, vals := range v {
		if !strings.HasPrefix(key, prefix) || !strings.HasSuffix(key, "[code]") {
			continue
		}
		if len(vals) == 0 || vals[0] != "EMAIL" {
			continue
		}

		emailKey := strings.Replace(key, "[code]", "[values][0][value]", 1)
		if emailVals, ok := v[emailKey]; ok && len(emailVals) > 0 {
			return emailVals[0]
		}
	}

	fallbackKey := fmt.Sprintf("contacts[%s][0][custom_fields][0][values][0][value]", op)
	if v := v.Get(fallbackKey); v != "" {
		return v
	}

	return ""
}

// MapContact маппит amoCRM form-urlencoded webhook в Contact
func MapContact(values url.Values) (*domain.Contact, string, error) {
	op := detectContactsOp(values)
	if op == "" {
		return nil, "", fmt.Errorf("cannot detect operation (add/update/delete)")
	}

	c := &domain.Contact{}

	contactIdKey := fmt.Sprintf("contacts[%s][0][id]", op)
	c.ID = values.Get(contactIdKey)

	accountIdKey := fmt.Sprintf("contacts[%s][0][account_id]", op)
	c.AccountId = values.Get(accountIdKey)
	if c.AccountId == "" {
		c.AccountId = values.Get("account[id]")
	}

	if op == "delete" {
		c.Deleted = true
		return c, op, nil
	}

	nameKey := fmt.Sprintf("contacts[%s][0][name]", op)
	c.Name = values.Get(nameKey)

	c.Email = extractEmail(values, op)

	return c, op, nil
}
