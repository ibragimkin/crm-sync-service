package service

import (
	"account-service/internal/application/repository"
	"account-service/internal/domain"
	"context"
	"errors"
	"fmt"
)

type AccountService struct {
	accountRepo     repository.AccountRepository
	integrationRepo repository.IntegrationRepository
}

func NewAccountService(accountRepo repository.AccountRepository, integrRepo repository.IntegrationRepository) *AccountService {
	return &AccountService{
		accountRepo:     accountRepo,
		integrationRepo: integrRepo}
}

func (s *AccountService) CreateAccount(ctx context.Context, account *domain.Account) error {
	err := s.accountRepo.Create(ctx, account)
	if err != nil {
		return fmt.Errorf("error creting account: %w", err)
	}
	return nil
}

func (s *AccountService) DeleteAccount(ctx context.Context, account *domain.Account) error {
	// В текущей версии при удалении аккаунта я удаляю все его интеграции.
	// При необходимости, в будущем добавлю в domain.Integration поле deleted и буду просто менять его.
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

func (s *AccountService) GetAccount(ctx context.Context, account *domain.Account) (*domain.Account, error) {
	account, err := s.accountRepo.Get(ctx, account.ID)
	if err != nil {
		return nil, fmt.Errorf("error getting account: %w", err)
	}
	return account, nil
}

func (s *AccountService) UpdateAccount(ctx context.Context, account *domain.Account) error {
	err := s.accountRepo.Update(ctx, account)
	if err != nil {
		return fmt.Errorf("error updating account: %w", err)
	}
	return nil
}
