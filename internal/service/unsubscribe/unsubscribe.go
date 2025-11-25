package unsubscribe

import (
	"context"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
)

// UnisenderClient - Клиент Unisender.
type UnisenderClient interface {
	UnsubscribeContacts(ctx context.Context, apiKey string, contacts []domain.Contact) error
}
