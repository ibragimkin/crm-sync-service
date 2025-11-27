package unisender

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
)

const (
	importContactsApiPath = "https://api.unisender.com/ru/api/importContacts"
)

func (u *Client) ImportContacts(ctx context.Context, apiKey string, contacts []domain.Contact) error {
	if len(contacts) > 500 {
		return fmt.Errorf("%v: unisender can accept maximum 500 contacts, got %v", http.StatusBadRequest, len(contacts))
	}
	values := formUrlPathValues(apiKey, contacts)
	values = addUrlPathValueActive(values, contacts)
	valuesUrl := values.Encode()
	urlStr := fmt.Sprintf("%s?%s", importContactsApiPath, valuesUrl)
	return u.sendContacts(ctx, urlStr)
}

// Вспомогательная функция для отправки контактов и получения ответов.
func (u *Client) sendContacts(ctx context.Context, urlStr string) error {
	req, err := http.NewRequestWithContext(ctx, "POST", urlStr, nil)
	if err != nil {
		return fmt.Errorf("%v: failed to create request: %w", http.StatusInternalServerError, err)
	}

	resp, err := u.http.Do(req)
	if err != nil {
		return fmt.Errorf("%v: failed to send request: %w", http.StatusInternalServerError, err)
	}
	defer resp.Body.Close()

	var response ImportContactsResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return fmt.Errorf("%v: failed to parse response: %w", http.StatusInternalServerError, err)
	}
	jsonString, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("%v: failed to parse response: %w", http.StatusInternalServerError, err)
	}
	log.Println(string(jsonString))

	if resp.StatusCode >= 400 {
		return fmt.Errorf("%v: error from Unisender: %s", resp.StatusCode, response.Result.Log)
	}
	return nil
}

func (u *Client) UnsubscribeContacts(ctx context.Context, apiKey string, contacts []domain.Contact) error {
	if len(contacts) > 500 {
		return fmt.Errorf("%v: unisender can accept maximum 500 contacts, got %v", http.StatusBadRequest, len(contacts))
	}
	values := formUrlPathValues(apiKey, contacts)
	values = addUrlPathValueInactive(values, len(contacts))
	valuesUrl := values.Encode()
	urlStr := fmt.Sprintf("%s?%s", importContactsApiPath, valuesUrl)
	return u.sendContacts(ctx, urlStr)
}

func formUrlPathValues(apiKey string, contacts []domain.Contact) *url.Values {
	values := url.Values{}
	values.Set("format", "json")
	values.Set("api_key", apiKey)

	// field_names
	values.Set("field_names[0]", "email")
	values.Set("field_names[1]", "Name")

	// data
	for i, c := range contacts {
		values.Set(fmt.Sprintf("data[%d][0]", i), c.Email)
		values.Set(fmt.Sprintf("data[%d][1]", i), c.Name)
	}
	return &values
}

func addUrlPathValueActive(values *url.Values, contacts []domain.Contact) *url.Values {
	values.Set("field_names[2]", "email_status")
	// data
	for i := 0; i < len(contacts); i++ {
		status := "active"
		if contacts[i].Deleted {
			status = "inactive"
		}
		values.Set(fmt.Sprintf("data[%d][2]", i), status)
	}
	return values
}

func addUrlPathValueInactive(values *url.Values, listLength int) *url.Values {
	values.Set("field_names[2]", "email_status")
	// data
	for i := 0; i < listLength; i++ {
		values.Set(fmt.Sprintf("data[%d][2]", i), "inactive")
		// ставлю 'inactive', а не 'unsubscribed', т.к. 'unsubscribed' делает статус неизменяемым.
	}
	return values
}

// ImportContactsResponse представляет ответ от Unisender API при импорте контактов.
type ImportContactsResponse struct {
	Result struct {
		Total     int `json:"total"`
		Inserted  int `json:"inserted"`
		Updated   int `json:"updated"`
		Deleted   int `json:"deleted"`
		NewEmails int `json:"new_emails"`
		Invalid   int `json:"invalid"`
		RoleBased int `json:"role_based"`
		Log       []struct {
			Index   string `json:"index"`
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"log"`
	} `json:"result"`
	Warnings []struct {
		Warning string `json:"warning"`
	} `json:"warnings"`
}
