package unisender

import (
	"net/http"
	"time"
)

type Client struct {
	http *http.Client
}

func NewClient(timeoutSeconds int) *Client {
	return &Client{
		http: &http.Client{
			Timeout: time.Duration(timeoutSeconds) * time.Second,
		},
	}
}
