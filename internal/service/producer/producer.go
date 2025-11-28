package producer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
)

const (
	jobDelay          = 0
	jobPriority       = 1024
	jobTimeout        = 60 * time.Second
	fullSyncJobType   = "full_sync"   // Все контакты
	singleSyncJobType = "single_sync" // Один контакт
)

type QueueClient interface {
	Enqueue(ctx context.Context, body []byte, priority uint32, delay, ttr time.Duration) (uint64, error)
}

type Service struct {
	contactService service.Contact
	client         QueueClient
}

func NewService(contactSvc service.Contact, client QueueClient) *Service {
	return &Service{
		contactService: contactSvc,
		client:         client,
	}
}

// ContactCreatedHook - обработчик хука о создании контакта, отправляет в очередь.
func (s *Service) ContactCreatedHook(ctx context.Context, contact *domain.Contact) error {
	contact.Synced = false
	err := s.contactService.CreateContact(ctx, contact)
	if err != nil {
		return fmt.Errorf("failed to create contact: %w", err)
	}
	_, err = s.ProduceSyncContactJob(ctx, contact.AccountId, contact.ID)
	if err != nil {
		return fmt.Errorf("failed to produce sync contact job: %w", err)
	}
	return nil
}

// FullSyncContactsRequest - обработчик запроса на полную синхронизацию, отправляет в очередь.
func (s *Service) FullSyncContactsRequest(ctx context.Context, accountId string) error {
	contacts, err := s.contactService.GetByAccountIdFromCRM(ctx, accountId)
	if err != nil {
		return fmt.Errorf("failed to get contacts: %w", err)
	}
	err = s.contactService.UpsertContacts(ctx, contacts)
	if err != nil {
		return fmt.Errorf("failed to upsert contacts: %w", err)
	}
	_, err = s.ProduceImportContactsJob(ctx, accountId)
	if err != nil {
		return fmt.Errorf("failed to produce import contacts job: %w", err)
	}
	return nil
}

// UpdateContactHook - обработчик хука об обновлении контакта, отправляет в очередь
func (s *Service) UpdateContactHook(ctx context.Context, contact *domain.Contact) error {
	contact.Synced = false
	err := s.contactService.UpdateContact(ctx, contact)
	if err != nil {
		return fmt.Errorf("failed to update contact: %w", err)
	}
	_, err = s.ProduceSyncContactJob(ctx, contact.AccountId, contact.ID)
	if err != nil {
		return fmt.Errorf("failed to produce sync contact job: %w", err)
	}
	return nil
}

// ProduceSyncContactJob - Создаёт задачу в очереди с JobType = singleSyncJobType (синхронизация одного контакта)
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

// ProduceImportContactsJob - Создаёт задачу в очереди с JobType = singleSyncJobType (синхронизация всех контактов аккаунта)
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
