package contact

import (
	"context"
	"fmt"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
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
)

type CRMClient interface {
	GetAllContactsRequest(ctx context.Context, token string) ([]domain.Contact, error)
}
type Service struct {
	accountRepo AccountRepository
	authService service.Auth
	crmClient   CRMClient
}

func NewService(accountRepository AccountRepository, authService service.Auth, crmClient CRMClient) *Service {
	return &Service{
		accountRepo: accountRepository,
		authService: authService,
		crmClient:   crmClient,
	}
}

func (s *Service) GetAllContacts(ctx context.Context, accountId string) ([]domain.Contact, error) {
	account, err := s.accountRepo.Get(ctx, accountId)
	if err != nil {
		return nil, fmt.Errorf("error getting account: %w", err)
	}
	expired := s.authService.CheckExpired(ctx, account.Expires)
	if expired {
		account, err = s.authService.UpdateToken(ctx, accountId)
		if err != nil {
			return nil, err
		}
	}
	contacts, err := s.crmClient.GetAllContactsRequest(ctx, account.AccessToken)
	if err != nil {
		return nil, err
	}
	return contacts, nil
}
