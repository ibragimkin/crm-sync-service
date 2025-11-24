package amocrm

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

const (
	amoDomain = "amocrm.ru"
)

// Client - Клиент для работы с API amoCRM
type Client struct {
	http      *http.Client
	subdomain string
	stateMap  map[string]string // key - state, value - integrationId. Будем проверять, что стэйт принадлежит нужной интеграции.
}

// NewClient - Создаёт нового HTTP-клиента amoCRM
func NewClient(timeoutSeconds int) *Client {
	return &Client{
		http: &http.Client{
			Timeout: time.Duration(timeoutSeconds) * time.Second,
		},
		stateMap: make(map[string]string),
	}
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

type ErrorResponse struct {
	Detail string `json:"detail"`
	Hint   string `json:"hint"`
	Status int    `json:"status"`
	Title  string `json:"title"`
	Type   string `json:"type"`
}
