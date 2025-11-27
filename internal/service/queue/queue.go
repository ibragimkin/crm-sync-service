package producer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

const (
	jobDelay          = 0
	jobPriority       = 1024
	jobTimeout        = 60 * time.Second
	fullSyncJobType   = "full_sync"   // Все контакты
	singleSyncJobType = "single_sync" // Один контакт
)

type ProducerClient interface {
	Enqueue(ctx context.Context, body []byte, priority uint32, delay, ttr time.Duration) (uint64, error)
}

type Service struct {
	client ProducerClient
}

func NewService(client ProducerClient) *Service {
	return &Service{
		client: client,
	}
}

// ProduceSyncContactJob - Создаёт задачу
func (s *Service) ProduceSyncContactJob(ctx context.Context, accountId, contactId string) (uint64, error) {
	payload := JobPayload{
		JobType:   singleSyncJobType,
		AccountId: accountId,
		ContactId: contactId,
	}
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

func (s *Service) ProduceImportContactsJob(ctx context.Context, accountId string) (uint64, error) {
	payload := JobPayload{
		JobType:   fullSyncJobType,
		AccountId: accountId,
	}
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
	JobType   string `json:"job_type"` // 'full_sync' - все контакты. 'contact_sync' - один контакт
	AccountId string `json:"account_id"`
	ContactId string `json:"contact_id,omitempty"`
}
