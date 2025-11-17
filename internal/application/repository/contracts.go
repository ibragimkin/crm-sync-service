package repository

import (
	"account-service/internal/domain"
	"context"
)

type (
	AccountRepository interface {
		Create(ctx context.Context, account *domain.Account) error
		Update(ctx context.Context, account *domain.Account) error
		Delete(ctx context.Context, id string) error
		Get(ctx context.Context, id string) (*domain.Account, error)
		GetAll(ctx context.Context) ([]domain.Account, error)
	}
	IntegrationRepository interface {
		Create(ctx context.Context, integration *domain.Integration) error
		Update(ctx context.Context, integration *domain.Integration) error
		Delete(ctx context.Context, id string) error
		Get(ctx context.Context, id string) (*domain.Integration, error)
		GetByAccountId(ctx context.Context, accountId string) ([]domain.Integration, error)
	}
)
