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
		GetAccount(ctx context.Context, id string) (*domain.Account, error)
		// UpdateAccount - обновляет данные существующего аккаунта.
		UpdateAccount(ctx context.Context, account *domain.Account) error
		// GetAllAccounts - возвращает список всех аккаунтов.
		GetAllAccounts(ctx context.Context) ([]domain.Account, error)
		// AddUnisenderKey - добавляет UnisenderKey в аккаунт с указанным id
		AddUnisenderKey(ctx context.Context, id string, unisenderKey string) error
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

	// Contact - интерфейс сервиса получения контактов.
	Contact interface {
		// GetByAccountIdFromCRM - возвращает список контактов для указанного аккаунта из CRM.
		GetByAccountIdFromCRM(ctx context.Context, accountId string) ([]domain.Contact, error)

		// GetByAccountId - возвращает список контактов для указанного аккаунта из БД.
		GetByAccountId(ctx context.Context, accountId string) ([]domain.Contact, error)

		// CreateContact - сохраняет контакт в БД
		CreateContact(ctx context.Context, contact *domain.Contact) error

		// UpdateContact - обновляет контакт в БД
		UpdateContact(ctx context.Context, contact *domain.Contact) error

		// UpsertContacts - добавляет слайс контактов в БД
		UpsertContacts(ctx context.Context, contacts []domain.Contact) error

		// GetContact - получает контакт по его id.
		GetContact(ctx context.Context, contactId string) (*domain.Contact, error)
	}

	// Auth - интерфейс сервиса авторизации и работы с токенами.
	Auth interface {
		// UpdateToken - обновляет refresh_token и access_token для указанного аккаунта.
		UpdateToken(ctx context.Context, accountId string) (*domain.Account, error)

		// GetAccessToken - получает refresh_token и access_token по integrationId (authorization_code flow).
		GetAccessToken(ctx context.Context, integrationId string) (*domain.Account, error)

		// CheckExpired - проверяет, истёк ли срок действия токена.
		CheckExpired(ctx context.Context, expires int64) bool

		// ProcessCallback - обрабатывает данные после входа пользователя
		ProcessCallback(ctx context.Context, authCode, state, integrationId string) error

		// GetAuthURL - генерирует ссылку для входа пользователя.
		GetAuthURL(ctx context.Context, integrationId string) (string, error)
	}

	// Sync - интерфейс сервиса для синхронизации контактов с внешним сервисом.
	Sync interface {
		SyncContactsToUnisenderFromCRM(ctx context.Context, accountId string) error
		UnsubscribeAccount(ctx context.Context, accountId string) error

		SendContactsToUnisender(ctx context.Context, accountId string) error
		SendOneContactToUnisender(ctx context.Context, contactId string) error
	}

	Producer interface {
		ProduceSyncContactJob(ctx context.Context, accountId, contactId string) (uint64, error)
		ProduceImportContactsJob(ctx context.Context, accountId string) (uint64, error)
		FullSyncContactsRequest(ctx context.Context, accountId string) error
		UpdateContactHook(ctx context.Context, contact *domain.Contact) error
		ContactCreatedHook(ctx context.Context, contact *domain.Contact) error
	}

	Consumer interface {
		DoJob(ctx context.Context) error
	}
)
