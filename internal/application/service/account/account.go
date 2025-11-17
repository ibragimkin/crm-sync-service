package account

import (
	"account-service/internal/application/repository"
	"account-service/internal/domain"
	"context"
	"errors"
	"fmt"
)

// Service - сервис для работы с аккаунтами и связанными интеграциями.
type Service struct {
	accountRepo     repository.AccountRepository
	integrationRepo repository.IntegrationRepository
}

// NewService - создаёт новый сервис аккаунтов.
func NewService(accountRepo repository.AccountRepository, integrRepo repository.IntegrationRepository) *Service {
	return &Service{
		accountRepo:     accountRepo,
		integrationRepo: integrRepo}
}

// CreateAccount - создаёт новый аккаунт.
func (s *Service) CreateAccount(ctx context.Context, account *domain.Account) error {
	err := s.accountRepo.Create(ctx, account)
	if err != nil {
		return fmt.Errorf("error creating account: %w", err)
	}
	return nil
}

// DeleteAccount - удаляет аккаунт и связанные с ним интеграции.
func (s *Service) DeleteAccount(ctx context.Context, account *domain.Account) error {
	integrations, err := s.integrationRepo.GetByAccountId(ctx, account.ID)
	if err == nil && len(integrations) > 0 {
		errs := make([]error, 0)
		for _, integration := range integrations {
			err := s.integrationRepo.Delete(ctx, integration.ID)
			if err != nil {
				errs = append(errs, err)
			}
		}
		if len(errs) > 0 {
			return fmt.Errorf("failed to delete integrations: %w", errors.Join(errs...))
		}
	}

	err = s.accountRepo.Delete(ctx, account.ID)
	if err != nil {
		return fmt.Errorf("error deleting account: %w", err)
	}
	return nil
}

// GetAccount - возвращает аккаунт по его ID.
func (s *Service) GetAccount(ctx context.Context, account *domain.Account) (*domain.Account, error) {
	account, err := s.accountRepo.Get(ctx, account.ID)
	if err != nil {
		return nil, fmt.Errorf("error getting account: %w", err)
	}
	return account, nil
}

// UpdateAccount - обновляет существующий аккаунт.
func (s *Service) UpdateAccount(ctx context.Context, account *domain.Account) error {
	err := s.accountRepo.Update(ctx, account)
	if err != nil {
		return fmt.Errorf("error updating account: %w", err)
	}
	return nil
}

// GetAllAccounts - возвращает список всех аккаунтов.
func (s *Service) GetAllAccounts(ctx context.Context) ([]domain.Account, error) {
	accounts, err := s.accountRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting all accounts: %w", err)
	}
	return accounts, nil
}
