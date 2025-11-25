package account

import (
	"context"
	"fmt"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"github.com/hashicorp/go-multierror"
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

// Service - сервис для работы с аккаунтами и связанными интеграциями.
type Service struct {
	accountRepo     AccountRepository
	integrationRepo IntegrationRepository
}

// NewService - создаёт новый сервис аккаунтов.
func NewService(accountRepo AccountRepository, integrRepo IntegrationRepository) *Service {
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
		errs := &multierror.Error{}
		for _, integration := range integrations {
			err := s.integrationRepo.Delete(ctx, integration.ID)
			if err != nil {
				errs = multierror.Append(errs, err)
			}
		}
		if errs != nil && errs.Len() > 0 {
			return fmt.Errorf("failed to delete integrations: %s", errs.Error())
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

// AddUnisenderKey - добавляет UnisenderKey в аккаунт с указанным id
func (s *Service) AddUnisenderKey(ctx context.Context, id string, unisenderKey string) error {
	account, err := s.accountRepo.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("error getting account: %w", err)
	}
	account.UnisenderKey = unisenderKey
	err = s.accountRepo.Update(ctx, account)
	if err != nil {
		return fmt.Errorf("error updating account: %w", err)
	}
	return nil
}

// UnsubscribeAccount - отписывает аккаунт.
func (s *Service) UnsubscribeAccount(ctx context.Context, id string) error {
	account, err := s.accountRepo.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("error getting account: %w", err)
	}
	account.IsUnsubscribed = true
	err = s.accountRepo.Update(ctx, account)
	if err != nil {
		return fmt.Errorf("error updating account: %w", err)
	}
	return nil

}
