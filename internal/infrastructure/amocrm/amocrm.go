package amocrm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/amocrm/dto"
	"io"
	"net/http"
	"time"
)

// Client - Клиент для работы с API amoCRM
type Client struct {
	http      *http.Client
	subdomain string
}

// NewClient - Создаёт нового HTTP-клиента amoCRM
func NewClient(timeoutSeconds int, subdomain string) *Client {
	return &Client{
		http: &http.Client{
			Timeout: time.Duration(timeoutSeconds) * time.Second,
		},
		subdomain: subdomain,
	}
}

// SendUpdateTokenRequest - Отправляет запрос на обновление токена по refresh_token
func (c *Client) SendUpdateTokenRequest(ctx context.Context, account *domain.Account, integration *domain.Integration) (*domain.Account, error) {
	url := fmt.Sprintf("https://%s/oauth2/access_token", c.subdomain)
	body := dto.TokenUpdateRequest{
		ClientID:     integration.ID,
		ClientSecret: integration.SecretKey,
		GrantType:    "refresh_token",
		RefreshToken: account.RefreshToken,
		RedirectURI:  integration.RedirectURL,
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("%v: failed to marshal request: %w", http.StatusInternalServerError, err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("%v: failed to build request: %w", http.StatusInternalServerError, err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%v: failed to call amoCRM: %w", http.StatusGatewayTimeout, err)
	}
	defer resp.Body.Close()

	// Успешный ответ
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var dtoResp dto.TokenUpdateResponse
		if err := json.NewDecoder(resp.Body).Decode(&dtoResp); err != nil {
			return nil, fmt.Errorf("%v: failed to parse success response: %w", http.StatusInternalServerError, err)
		}
		updatedAccount := &domain.Account{}
		updatedAccount.ID = account.ID
		updatedAccount.AccessToken = dtoResp.AccessToken
		updatedAccount.RefreshToken = dtoResp.RefreshToken
		updatedAccount.Expires = dtoResp.ServerTime + dtoResp.ExpiresIn

		return updatedAccount, nil
	}

	// Ошибка
	var errResp dto.ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		return nil, fmt.Errorf("amoCRM returned HTTP %d: failed to parse error body: %w",
			resp.StatusCode, err)
	}

	return nil, fmt.Errorf("amoCRM error %d: %s\n %s\n %s",
		errResp.Status, errResp.Title, errResp.Detail, errResp.Hint)
}

// GetAccessTokenRequest - Получает новый access_token по authorization_code
func (c *Client) GetAccessTokenRequest(ctx context.Context, integration *domain.Integration) (*domain.Account, error) {
	url := fmt.Sprintf("https://%s/oauth2/access_token", c.subdomain)
	body := dto.TokenExchangeRequest{
		ClientID:     integration.ID,
		ClientSecret: integration.SecretKey,
		GrantType:    "authorization_code",
		Code:         integration.AuthCode,
		RedirectURI:  integration.RedirectURL,
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("%v: failed to marshal request: %w", http.StatusInternalServerError, err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("%v: failed to build request: %w", http.StatusInternalServerError, err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%v: failed to call amoCRM: %w", http.StatusGatewayTimeout, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var dtoResp dto.TokenExchangeResponse
		if err := json.NewDecoder(resp.Body).Decode(&dtoResp); err != nil {
			return nil, fmt.Errorf("%v failed to parse success response: %w", http.StatusInternalServerError, err)
		}

		account := &domain.Account{}
		account.ID = integration.AccountID
		account.AccessToken = dtoResp.AccessToken
		account.RefreshToken = dtoResp.RefreshToken
		account.Expires = dtoResp.ServerTime + dtoResp.ExpiresIn

		return account, nil
	}

	var errResp dto.ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		return nil, fmt.Errorf("amoCRM returned HTTP %d: failed to parse error body: %w",
			resp.StatusCode, err)
	}

	return nil, fmt.Errorf("amoCRM error %d: %s\n %s\n %s",
		errResp.Status, errResp.Title, errResp.Detail, errResp.Hint)
}

// GetAllContactsRequest - Получает список контактов из amoCRM
func (c *Client) GetAllContactsRequest(ctx context.Context, token string) ([]domain.Contact, error) {
	url := fmt.Sprintf("https://%s/api/v4/contacts", c.subdomain)
	resp, err := c.sendRequestWithToken(ctx, url, "GET", token)
	if err != nil {
		return nil, fmt.Errorf("%v: failed to call amoCRM: %w", http.StatusInternalServerError, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("401: unauthorized: access token expired or invalid")
	}

	// успешный ответ
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("%v: failed to read response: %w", http.StatusInternalServerError, err)
		}
		responseDto := dto.ContactsResponse{}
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
	var errResp dto.ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		return nil, fmt.Errorf("amoCRM returned HTTP %d: failed to parse error body: %w",
			resp.StatusCode, err)
	}

	return nil, fmt.Errorf("amoCRM error %d: %s\n %s\n %s",
		errResp.Status, errResp.Title, errResp.Detail, errResp.Hint)
}

// Отправляет HTTP-запрос с токеном авторизации на указанный url с указанным методом.
func (c *Client) sendRequestWithToken(ctx context.Context, url string, method string, token string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, fmt.Errorf("%v: failed to create request: %w", http.StatusInternalServerError, err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%v: failed to execute request: %w", http.StatusInternalServerError, err)
	}
	return resp, err
}
