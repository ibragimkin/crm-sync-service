package integration

import (
	"context"
	"errors"
	"fmt"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
)

type (
	// AccountRepository - интерфейс репозитория для работы с аккаунтами.
	AccountRepository interface {
		// Create - сохраняет новый аккаунт.
		Create(ctx context.Context, account *domain.Account) error
		// Update - обновляет существующий аккаунт.
		Update(ctx context.Context, account *domain.Account) error
		// Delete - удаляет аккаунт по ID.
		Delete(ctx context.Context, id string) error
		// Get - возвращает аккаунт по ID.
		Get(ctx context.Context, id string) (*domain.Account, error)
		// GetAll - возвращает список всех аккаунтов.
		GetAll(ctx context.Context) ([]domain.Account, error)
	}

	// IntegrationRepository - интерфейс репозитория для работы с интеграциями.
	IntegrationRepository interface {
		// Create - сохраняет новую интеграцию.
		Create(ctx context.Context, integration *domain.Integration) error
		// Update - обновляет существующую интеграцию.
		Update(ctx context.Context, integration *domain.Integration) error
		// Delete - удаляет интеграцию по ID.
		Delete(ctx context.Context, id string) error
		// Get - возвращает интеграцию по ID.
		Get(ctx context.Context, id string) (*domain.Integration, error)
		// GetByAccountId - возвращает интеграции, связанные с аккаунтом.
		GetByAccountId(ctx context.Context, accountId string) ([]domain.Integration, error)
	}
)

// Service - сервис для работы с интеграциями и проверкой связанных аккаунтов.
type Service struct {
	integrationRepo IntegrationRepository
	accRepo         AccountRepository
}

// NewService - создаёт новый сервис интеграций.
func NewService(integrRepo IntegrationRepository, accRepo AccountRepository) *Service {
	return &Service{
		integrationRepo: integrRepo,
		accRepo:         accRepo,
	}
}

// CreateIntegration - создаёт новую интеграцию.
func (s *Service) CreateIntegration(ctx context.Context, integration *domain.Integration) error {
	if _, err := s.accRepo.Get(ctx, integration.AccountID); err != nil {
		return fmt.Errorf("account with id %s not found: %w", integration.AccountID, err)
	}

	if existing, _ := s.integrationRepo.Get(ctx, integration.ID); existing != nil {
		return fmt.Errorf("integration with id %s already exists", integration.ID)
	}

	if err := s.integrationRepo.Create(ctx, integration); err != nil {
		return fmt.Errorf("error creating integration: %w", err)
	}

	return nil
}

// DeleteIntegration - удаляет интеграцию по ID.
func (s *Service) DeleteIntegration(ctx context.Context, id string) error {
	if err := s.integrationRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("error deleting integration: %w", err)
	}
	return nil
}

// GetIntegration - возвращает интеграцию по её ID.
func (s *Service) GetIntegration(ctx context.Context, id string) (*domain.Integration, error) {
	integration, err := s.integrationRepo.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("error getting integration: %w", err)
	}
	return integration, nil
}

// UpdateIntegration - обновляет существующую интеграцию.
func (s *Service) UpdateIntegration(ctx context.Context, integration *domain.Integration) error {
	if _, err := s.integrationRepo.Get(ctx, integration.ID); err != nil {
		return fmt.Errorf("integration with id %s not found: %w", integration.ID, err)
	}

	if _, err := s.accRepo.Get(ctx, integration.AccountID); err != nil {
		return fmt.Errorf("account with id %s not found: %w", integration.AccountID, err)
	}

	if err := s.integrationRepo.Update(ctx, integration); err != nil {
		return fmt.Errorf("error updating integration: %w", err)
	}

	return nil
}

// GetByAccountId - возвращает все интеграции, связанные с указанным аккаунтом.
func (s *Service) GetByAccountId(ctx context.Context, accountId string) ([]domain.Integration, error) {
	integrations, err := s.integrationRepo.GetByAccountId(ctx, accountId)
	if err != nil {
		return nil, fmt.Errorf("error getting integrations: %w", err)
	}
	if len(integrations) == 0 {
		return nil, errors.New("no integrations found")
	}
	return integrations, nil
}
