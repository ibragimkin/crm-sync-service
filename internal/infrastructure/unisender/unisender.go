package unisender

import (
	"net/http"
	"time"
)

type Client struct {
	http *http.Client
}

func NewClient(timeoutSeconds int) *Client {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 5 // Значение по умолчанию.
	}
	return &Client{
		http: &http.Client{
			Timeout: time.Duration(timeoutSeconds) * time.Second,
		},
	}
}
