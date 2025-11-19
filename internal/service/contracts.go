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

	Contact interface {
		GetAllContacts(ctx context.Context, accountId string) ([]domain.Contact, error)
	}

	Auth interface {
		UpdateToken(ctx context.Context, accountId string) (*domain.Account, error)
		GetAccessToken(ctx context.Context, integrationId string) (*domain.Account, error)
		CheckExpired(ctx context.Context, expires int64) bool
	}
)

type ()
