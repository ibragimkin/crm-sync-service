package auth

import (
	"context"
	"fmt"
	"time"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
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

// OAuthClient - интерфейс клиента OAuth для работы с токенами amoCRM.
type OAuthClient interface {
	SendUpdateTokenRequest(ctx context.Context, account *domain.Account, integration *domain.Integration) (*domain.TokenData, error)
	GetAccessTokenRequest(ctx context.Context, integration *domain.Integration, account *domain.Account) (*domain.TokenData, error)
	GenerateOAuthURL(ctx context.Context, integration *domain.Integration) string
	CheckState(ctx context.Context, integrationId string, state string) error
}

// Service - сервис OAuth, который управляет обновлением и получением токенов.
type Service struct {
	accountRepo     AccountRepository
	integrationRepo IntegrationRepository
	authClient      OAuthClient
}

// NewService - создаёт новый OAuth-сервис.
func NewService(accountRepository AccountRepository, integrationRepository IntegrationRepository, oauthClient OAuthClient) *Service {
	return &Service{
		accountRepo:     accountRepository,
		integrationRepo: integrationRepository,
		authClient:      oauthClient,
	}
}

// UpdateToken - обновляет access_token и refresh_token для указанного аккаунта.
func (s *Service) UpdateToken(ctx context.Context, accountId string) (*domain.Account, error) {
	account, err := s.accountRepo.Get(ctx, accountId)
	if err != nil || account == nil {
		return nil, fmt.Errorf("error getting account: %w", err)
	}
	if account.RefreshToken == "" {
		return nil, fmt.Errorf("no refresh token in account %s", accountId)
	}

	integrations, err := s.integrationRepo.GetByAccountId(ctx, accountId)
	if err != nil {
		return nil, fmt.Errorf("error getting integration: %w", err)
	}
	if len(integrations) == 0 {
		return nil, fmt.Errorf("no integration found for account %s", accountId)
	}

	integration := integrations[0]
	tokenData, err := s.authClient.SendUpdateTokenRequest(ctx, account, &integration)
	if err != nil {
		return nil, fmt.Errorf("error refreshing token: %w", err)
	}
	account, err = updateAccountsTokens(account, tokenData)
	err = s.accountRepo.Update(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("error updating account: %w", err)
	}

	return account, nil
}

// GetAccessToken - получает access_token и refresh_token по authorization_code.
func (s *Service) GetAccessToken(ctx context.Context, integrationId string) (*domain.Account, error) {
	integration, err := s.integrationRepo.Get(ctx, integrationId)
	if err != nil {
		return nil, fmt.Errorf("error getting integration: %w", err)
	}
	account, err := s.accountRepo.Get(ctx, integration.AccountID)
	tokenData, err := s.authClient.GetAccessTokenRequest(ctx, integration, account)
	if err != nil {
		return nil, fmt.Errorf("error getting access token: %w", err)
	}
	account, err = updateAccountsTokens(account, tokenData)
	if err != nil {
		return nil, fmt.Errorf("error updating access token: %w", err)
	}
	err = s.accountRepo.Update(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("error updating account: %w", err)
	}

	return account, nil
}

// CheckExpired - проверяет, истёк ли срок действия токена.
func (s *Service) CheckExpired(ctx context.Context, expires int64) bool {
	now := time.Now().Unix()
	return now >= expires
}

// ProcessCallback - обрабатывает результат входа.
func (s *Service) ProcessCallback(ctx context.Context, authCode, state, integrationId string) error {
	err := s.authClient.CheckState(ctx, integrationId, state)
	if err != nil {
		return fmt.Errorf("error checking state: %w", err)
	}

	integration, err := s.integrationRepo.Get(ctx, integrationId)
	if err != nil {
		return fmt.Errorf("error getting integration: %w", err)
	}
	integration.AuthCode = authCode
	err = s.integrationRepo.Update(ctx, integration)
	if err != nil {
		return fmt.Errorf("error updating integration: %w", err)
	}
	return nil
}

// GetAuthURL - генерирует ссылку для входа пользователя.
func (s *Service) GetAuthURL(ctx context.Context, integrationId string) (string, error) {
	integration, err := s.integrationRepo.Get(ctx, integrationId)
	if err != nil {
		return "", err
	}
	if integration.SecretKey == "" {
		return "", fmt.Errorf("no secret key in integration")
	}
	url := s.authClient.GenerateOAuthURL(ctx, integration)
	return url, nil
}

func updateAccountsTokens(account *domain.Account, tokenData *domain.TokenData) (*domain.Account, error) {
	if tokenData == nil || tokenData.ID != account.ID {
		return nil, fmt.Errorf("invalid token data")
	}
	account.AccessToken = tokenData.AccessToken
	account.RefreshToken = tokenData.RefreshToken
	account.Expires = tokenData.Expires
	return account, nil
}
