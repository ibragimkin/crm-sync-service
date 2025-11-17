package integration

import (
	"account-service/internal/application/repository"
	"account-service/internal/domain"
	"context"
	"errors"
	"fmt"
)

type Service struct {
	integrationRepo repository.IntegrationRepository
	accRepo         repository.AccountRepository
}

func NewService(integrRepo repository.IntegrationRepository, accRepo repository.AccountRepository) *Service {
	return &Service{
		integrationRepo: integrRepo,
		accRepo:         accRepo,
	}
}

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

func (s *Service) DeleteIntegration(ctx context.Context, id string) error {
	if err := s.integrationRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("error deleting integration: %w", err)
	}
	return nil
}

func (s *Service) GetIntegration(ctx context.Context, id string) (*domain.Integration, error) {
	integration, err := s.integrationRepo.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("error getting integration: %w", err)
	}
	return integration, nil
}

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
