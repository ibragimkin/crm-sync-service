package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

const (
	jobDelay    = 0
	jobPriority = 1024
	jobTimeout  = 60 * time.Second
)

type QueueClient interface {
	Enqueue(ctx context.Context, body []byte, priority uint32, delay, ttr time.Duration) (uint64, error)
}

type Service struct {
	client QueueClient
}

func NewService(client QueueClient) *Service {
	return &Service{
		client: client,
	}
}

// ProduceAccountJob - Создаёт задачу
func (s *Service) ProduceAccountJob(ctx context.Context, body any) (uint64, error) {
	payload := JobPayload{AccountId: accountId}
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal job payload: %w", err)
	}

	id, err := s.client.Enqueue(ctx, jsonPayload, jobPriority, jobDelay, jobTimeout)
	if err != nil {
		return 0, fmt.Errorf("failed to enqueue job: %w", err)
	}
	return id, nil
}

type JobPayload struct {
	AccountId string `json:"account_id"`
}
