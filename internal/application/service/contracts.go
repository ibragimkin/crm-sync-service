package service

import (
	"account-service/internal/domain"
	"context"
)

type (
	Account interface {
		CreateAccount(ctx context.Context, account *domain.Account) error
		DeleteAccount(ctx context.Context, account *domain.Account) error
		GetAccount(ctx context.Context, account *domain.Account) (*domain.Account, error)
		UpdateAccount(ctx context.Context, account *domain.Account) error
		GetAllAccounts(ctx context.Context) ([]domain.Account, error)
	}
	Integration interface {
		CreateIntegration(ctx context.Context, integration *domain.Integration) error
		DeleteIntegration(ctx context.Context, id string) error
		GetIntegration(ctx context.Context, id string) (*domain.Integration, error)
		UpdateIntegration(ctx context.Context, integration *domain.Integration) error
		GetByAccountId(ctx context.Context, accountId string) ([]domain.Integration, error)
	}
)

type ()
