package amocrm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"github.com/hashicorp/go-multierror"
)

const (
	getAccessTokenApiPath = "oauth2/access_token"
)

// SendUpdateTokenRequest - Отправляет запрос на обновление токена по refresh_token
func (c *Client) SendUpdateTokenRequest(ctx context.Context, account *domain.Account, integration *domain.Integration) (*domain.TokenData, error) {
	url := fmt.Sprintf("https://%s.%s/%s", account.Subdomain, amoDomain, getAccessTokenApiPath)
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
		tokenData := &domain.TokenData{}
		tokenData.ID = account.ID
		tokenData.AccessToken = dtoResp.AccessToken
		tokenData.RefreshToken = dtoResp.RefreshToken
		tokenData.Expires = dtoResp.ServerTime + dtoResp.ExpiresIn

		return tokenData, nil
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
func (c *Client) GetAccessTokenRequest(ctx context.Context, integration *domain.Integration, account *domain.Account) (*domain.TokenData, error) {
	url := fmt.Sprintf("https://%s.%s/%s", account.Subdomain, amoDomain, getAccessTokenApiPath)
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

		tokenData := &domain.TokenData{}
		tokenData.ID = integration.AccountID
		tokenData.AccessToken = dtoResp.AccessToken
		tokenData.RefreshToken = dtoResp.RefreshToken
		tokenData.Expires = dtoResp.ServerTime + dtoResp.ExpiresIn
		return tokenData, nil
	}

	var errResp ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		return nil, fmt.Errorf("amoCRM returned HTTP %d: failed to parse error body: %w",
			resp.StatusCode, err)
	}

	return nil, fmt.Errorf("amoCRM error %d: %s\n %s\n %s",
		errResp.Status, errResp.Title, errResp.Detail, errResp.Hint)
}

// GenerateOAuthURL - генерирует ссылку для входа. После входа на redirect_url отправится auth_code.
func (c *Client) GenerateOAuthURL(ctx context.Context, integration *domain.Integration) string {
	state := "test_state"
	c.stateMap[state] = integration.ID
	authUrl := fmt.Sprintf(" https://www.amocrm.ru/oauth?client_id=%s&state=%s&mode=%s",
		integration.ID, state, "popup")
	return authUrl
}

// CheckState - проверяет, чтобы входящий state существовал и чтобы исходящий state имел тот же integrationId, что и входящий.
func (c *Client) CheckState(ctx context.Context, integrationId string, state string) error {
	val, ok := c.stateMap[state]
	if !ok {
		return fmt.Errorf("%v: no state map entry for %s found", http.StatusNotFound, state)
	}
	if val != integrationId {
		return fmt.Errorf("%v: integrationId for %s does not match with %s", http.StatusNotFound, state, integrationId)
	}
	delete(c.stateMap, state)
	return nil
}

func parseParameters(r *http.Request, keys ...string) ([]string, error) {
	errs := &multierror.Error{}
	result := make([]string, 0)
	for _, key := range keys {
		value := r.URL.Query().Get(key)
		if value == "" {
			errs = multierror.Append(errs, fmt.Errorf("missing %s parameter", key))
		} else {
			result = append(result, value)
		}
	}
	return result, errs.ErrorOrNil()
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
