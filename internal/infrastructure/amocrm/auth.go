package amocrm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
)

// SendUpdateTokenRequest - Отправляет запрос на обновление токена по refresh_token
func (c *Client) SendUpdateTokenRequest(ctx context.Context, account *domain.Account, integration *domain.Integration) (*domain.Account, error) {
	url := fmt.Sprintf("https://%s/oauth2/access_token", c.subdomain)
	body := TokenUpdateRequest{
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
		var dtoResp TokenUpdateResponse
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
	var errResp ErrorResponse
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
	body := TokenExchangeRequest{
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
		var dtoResp TokenExchangeResponse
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

	var errResp ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		return nil, fmt.Errorf("amoCRM returned HTTP %d: failed to parse error body: %w",
			resp.StatusCode, err)
	}

	return nil, fmt.Errorf("amoCRM error %d: %s\n %s\n %s",
		errResp.Status, errResp.Title, errResp.Detail, errResp.Hint)
}

type TokenUpdateRequest struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	GrantType    string `json:"grant_type"`
	RefreshToken string `json:"refresh_token"`
	RedirectURI  string `json:"redirect_uri"`
}

type TokenUpdateResponse struct {
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	ServerTime   int64  `json:"server_time"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type TokenExchangeRequest struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	GrantType    string `json:"grant_type"`
	Code         string `json:"code"`
	RedirectURI  string `json:"redirect_uri"`
}

type TokenExchangeResponse struct {
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	ServerTime   int64  `json:"server_time"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}
