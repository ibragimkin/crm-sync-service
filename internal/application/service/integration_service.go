package service

import (
	"account-service/internal/application/repository"
	"account-service/internal/domain"
	"context"
	"fmt"
)

type IntegrationService struct {
	integrationRepo repository.IntegrationRepository
	accRepo         repository.AccountRepository
}

func NewIntegrationService(integrRepo repository.IntegrationRepository, accRepo repository.AccountRepository) *IntegrationService {
	return &IntegrationService{
		integrationRepo: integrRepo,
		accRepo:         accRepo,
	}
}

func (s *IntegrationService) CreateIntegration(ctx context.Context, integration *domain.Integration) error {
	_, err := s.accRepo.Get(ctx, integration.AccountID)
	if err != nil {
		return fmt.Errorf("no matching account with id %w", integration.AccountID)
	}
	err = s.integrationRepo.Create(ctx, integration)
	if err != nil {
		return fmt.Errorf("error creting integration: %w", err)
	}
	return nil
}

func (s *IntegrationService) DeleteIntegration(ctx context.Context, integration *domain.Integration) error {
	err := s.integrationRepo.Delete(ctx, integration.ID)
	if err != nil {
		return fmt.Errorf("error deleting integration: %w", err)
	}
	return nil
}

func (s *IntegrationService) GetIntegration(ctx context.Context, integration *domain.Integration) (*domain.Integration, error) {
	integration, err := s.integrationRepo.Get(ctx, integration.ID)
	if err != nil {
		return nil, fmt.Errorf("error getting integration: %w", err)
	}
	return integration, nil
}

func (s *IntegrationService) UpdateIntegration(ctx context.Context, integration *domain.Integration) error {
	_, err := s.accRepo.Get(ctx, integration.AccountID)
	if err != nil {
		return fmt.Errorf("no matching account with new id %w", integration.AccountID)
	}
	err = s.integrationRepo.Update(ctx, integration)
	if err != nil {
		return fmt.Errorf("error updating integration: %w", err)
	}
	return nil
}
