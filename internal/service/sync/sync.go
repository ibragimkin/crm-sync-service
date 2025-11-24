package sync

import (
	"context"
	"fmt"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
)

// AccountRepository - интерфейс репозитория для работы с аккаунтами.
type AccountRepository interface {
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

// UnisenderClient - Клиент Unisender.
type UnisenderClient interface {
	ImportContacts(ctx context.Context, apiKey string, listID string, contacts []domain.Contact) error
}

type Service struct {
	accountRepository AccountRepository
	contactService    service.Contact
	unisenderClient   UnisenderClient
}

func NewService(repository AccountRepository, contactService service.Contact, unisenderClient UnisenderClient) *Service {
	return &Service{
		accountRepository: repository,
		contactService:    contactService,
		unisenderClient:   unisenderClient,
	}
}
func (s *Service) SyncContactsToUnisender(ctx context.Context, accountId string) error {
	account, err := s.accountRepository.Get(ctx, accountId)
	if err != nil {
		return fmt.Errorf("failed to get account: %w", err)
	}
	if account.UnisenderKey == "" {
		return fmt.Errorf("no unisender key for account %s", accountId)
	}

	contacts, err := s.contactService.GetAllContacts(ctx, accountId)
	if err != nil {
		return fmt.Errorf("failed to get contacts: %w", err)
	}

	err = s.unisenderClient.ImportContacts(ctx, account.UnisenderKey, account.ID, contacts)
	if err != nil {
		return fmt.Errorf("failed to import contacts: %w", err)
	}
	return nil
}
