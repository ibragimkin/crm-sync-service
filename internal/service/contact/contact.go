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
		// Get - возвращает аккаунт по ID.
		Get(ctx context.Context, id string) (*domain.Account, error)
	}

	// ContactRepository - интерфейс репозитория для работы с контактами.
	ContactRepository interface {
		Get(ctx context.Context, id string) (*domain.Contact, error)
		Create(ctx context.Context, contact *domain.Contact) error
		Update(ctx context.Context, contact *domain.Contact) error
		GetByAccountId(ctx context.Context, accountId string) ([]domain.Contact, error)
		Upsert(ctx context.Context, contacts []domain.Contact) error
	}
)

// CRMClient - интерфейс клиента CRM.
type CRMClient interface {
	GetAllContactsRequest(ctx context.Context, account *domain.Account) ([]domain.Contact, error)
}

// Service - сервис работы с контактами.
type Service struct {
	accountRepo AccountRepository
	contactRepo ContactRepository
	authService service.Auth
	crmClient   CRMClient
}

// NewService - создаёт сервис для получения контактов.
func NewService(accountRepository AccountRepository, authService service.Auth, crmClient CRMClient, repository ContactRepository) *Service {
	return &Service{
		accountRepo: accountRepository,
		authService: authService,
		crmClient:   crmClient,
		contactRepo: repository,
	}
}

func (s *Service) CreateContact(ctx context.Context, contact *domain.Contact) error {
	err := s.contactRepo.Create(ctx, contact)
	if err != nil {
		return fmt.Errorf("failed to create contact: %w", err)
	}
	return nil
}

func (s *Service) UpdateContact(ctx context.Context, contact *domain.Contact) error {
	err := s.contactRepo.Update(ctx, contact)
	if err != nil {
		return fmt.Errorf("failed to update contact: %w", err)
	}
	return nil
}

// GetByAccountIdFromCRM - возвращает все контакты для указанного аккаунта из CRM, обновляя токен при необходимости.
func (s *Service) GetByAccountIdFromCRM(ctx context.Context, accountId string) ([]domain.Contact, error) {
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

	contacts, err := s.crmClient.GetAllContactsRequest(ctx, account)
	if err != nil {
		return nil, err
	}
	err = s.contactRepo.Upsert(ctx, contacts)
	if err != nil {
		return nil, err
	}
	return contacts, nil
}

// GetByAccountId - получает все контакты аккаунта из БД.
func (s *Service) GetByAccountId(ctx context.Context, accountId string) ([]domain.Contact, error) {
	contacts, err := s.contactRepo.GetByAccountId(ctx, accountId)
	if err != nil {
		return nil, fmt.Errorf("error getting contacts: %w", err)
	}
	return contacts, nil
}

// UpsertContacts - сохраняет слайс контактов в БД.
func (s *Service) UpsertContacts(ctx context.Context, contacts []domain.Contact) error {
	err := s.contactRepo.Upsert(ctx, contacts)
	if err != nil {
		return fmt.Errorf("failed to upsert contacts: %w", err)
	}
	return nil
}

// GetContact - получает контакт  по его айди.
func (s *Service) GetContact(ctx context.Context, contactId string) (*domain.Contact, error) {
	contact, err := s.contactRepo.Get(ctx, contactId)
	if err != nil {
		return nil, fmt.Errorf("error getting contact: %w", err)
	}
	return contact, nil
}
