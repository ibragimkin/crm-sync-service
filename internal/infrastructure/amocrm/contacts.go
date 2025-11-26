package amocrm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
)

// ContactsResponse - DTO для ответа от .../api/v4/contacts
type ContactsResponse struct {
	Page     int `json:"_page"`
	Embedded struct {
		Contacts  []AmoContact `json:"contacts"`
		AccountID string       `json:"account_id"`
	} `json:"_embedded"`
}

type AmoContact struct {
	ID        uint64 `json:"id"`
	Name      string `json:"name"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`

	CustomFields []CustomField `json:"custom_fields_values"`
}

type CustomField struct {
	FieldID   int64        `json:"field_id"`
	FieldName string       `json:"field_name"`
	FieldCode string       `json:"field_code"`
	Values    []FieldValue `json:"values"`
}

type FieldValue struct {
	Value    string `json:"value"`
	EnumID   int64  `json:"enum_id"`
	EnumCode string `json:"enum_code"`
}

const (
	contactsApiPath = "api/v4/contacts"
)

// GetAllContactsRequest - Получает список контактов из amoCRM
func (c *Client) GetAllContactsRequest(ctx context.Context, account *domain.Account) ([]domain.Contact, error) {
	url := fmt.Sprintf("https://%s.%s/%s", account.Subdomain, amoDomain, contactsApiPath)
	resp, err := c.sendRequestWithToken(ctx, url, "GET", account.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("%v: failed to call amoCRM: %w", http.StatusInternalServerError, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("%v: unauthorized: access token expired or invalid", http.StatusUnauthorized)
	}

	// успешный ответ
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("%v: failed to read response: %w", http.StatusInternalServerError, err)
		}
		responseDto := ContactsResponse{}
		err = json.Unmarshal(body, &responseDto)
		if err != nil {
			return nil, fmt.Errorf("%v: failed to unmarshal response: %w", http.StatusInternalServerError, err)
		}
		contacts := mapAmoToDomainContact(&responseDto)
		if len(contacts) == 0 {
			return nil, fmt.Errorf("%v: no contacts found", http.StatusNotFound)
		}
		return contacts, nil
	}

	// ошибка
	var errResp ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		return nil, fmt.Errorf("amoCRM returned HTTP %d: failed to parse error body: %w",
			resp.StatusCode, err)
	}

	return nil, fmt.Errorf("amoCRM error %d: %s\n %s\n %s",
		errResp.Status, errResp.Title, errResp.Detail, errResp.Hint)
}
