package service

import (
	"context"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
)

type (
	// Account - интерфейс сервиса для работы с аккаунтами.
	Account interface {
		// CreateAccount - создаёт новый аккаунт.
		CreateAccount(ctx context.Context, account *domain.Account) error
		// DeleteAccount - удаляет аккаунт и его связанные данные.
		DeleteAccount(ctx context.Context, account *domain.Account) error
		// GetAccount - возвращает аккаунт по указанному ID.
		GetAccount(ctx context.Context, account *domain.Account) (*domain.Account, error)
		// UpdateAccount - обновляет данные существующего аккаунта.
		UpdateAccount(ctx context.Context, account *domain.Account) error
		// GetAllAccounts - возвращает список всех аккаунтов.
		GetAllAccounts(ctx context.Context) ([]domain.Account, error)
	}

	// Integration - интерфейс сервиса для работы с интеграциями.
	Integration interface {
		// CreateIntegration - создаёт новую интеграцию.
		CreateIntegration(ctx context.Context, integration *domain.Integration) error
		// DeleteIntegration - удаляет интеграцию по ID.
		DeleteIntegration(ctx context.Context, id string) error
		// GetIntegration - возвращает интеграцию по указанному ID.
		GetIntegration(ctx context.Context, id string) (*domain.Integration, error)
		// UpdateIntegration - обновляет данные существующей интеграции.
		UpdateIntegration(ctx context.Context, integration *domain.Integration) error
		// GetByAccountId - возвращает список интеграций, привязанных к аккаунту.
		GetByAccountId(ctx context.Context, accountId string) ([]domain.Integration, error)
	}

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

type ()
