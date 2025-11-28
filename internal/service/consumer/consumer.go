package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/sync"
)

const (
	timeoutSeconds    = 10
	fullSyncJobType   = "full_sync"   // Все контакты
	singleSyncJobType = "single_sync" // Один контакт
)

type QueueConsumer interface {
	GetJob(timeoutSeconds int) ([]byte, error)
}

type Service struct {
	syncService   *sync.Service
	queueConsumer QueueConsumer
}

func NewService(syncSvc *sync.Service, queueConsumer QueueConsumer) *Service {
	return &Service{
		syncService:   syncSvc,
		queueConsumer: queueConsumer}
}

// DoJob - получает задачу, определяет её тип и делает её.
func (s *Service) DoJob(ctx context.Context) error {
	jobPayload, err := s.GetJob()
	if err != nil {
		return err
	}

	switch jobPayload.JobType {
	case fullSyncJobType:
		err = s.syncService.SendContactsToUnisender(ctx, jobPayload.AccountId)
		if err != nil {
			return err
		}
	case singleSyncJobType:
		err = s.syncService.SendOneContactToUnisender(ctx, jobPayload.ContactId)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("job type '%s' not supported", jobPayload.JobType)
	}
	return nil
}

// GetJob - получает задачу из QueueConsumer и парсит её в JobPayload.
func (s *Service) GetJob() (*JobPayload, error) {
	body, err := s.queueConsumer.GetJob(timeoutSeconds)
	if err != nil {
		if errors.Is(err, service.ErrorTimeout) {
			return nil, service.ErrorTimeout
		}
		return nil, fmt.Errorf("error doing job: %v", err)
	}
	jobPayload := JobPayload{}
	err = json.Unmarshal(body, &jobPayload)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling job: %v", err)
	}
	return &jobPayload, nil
}

type JobPayload struct {
	JobType   string `json:"job_type"`
	AccountId string `json:"account_id"`
	ContactId string `json:"contact_id"`
}
