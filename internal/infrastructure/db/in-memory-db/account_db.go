package in_memory_db

import (
	"context"
	"fmt"
	"sync"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
)

type AccountDb struct {
	mu   sync.RWMutex
	data map[string]*domain.Account
}

func NewAccountRepository() *AccountDb {
	return &AccountDb{
		data: make(map[string]*domain.Account),
	}
}

func (r *AccountDb) Create(ctx context.Context, account *domain.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exist := r.data[account.ID]; exist {
		return fmt.Errorf("account with id %v already exists", account.ID)
	}
	r.data[account.ID] = account
	return nil
}

func (r *AccountDb) Update(ctx context.Context, account *domain.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exist := r.data[account.ID]; !exist {
		return fmt.Errorf("account with id %v does not exist", account.ID)
	}
	r.data[account.ID] = account
	return nil
}

func (r *AccountDb) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exist := r.data[id]; !exist {
		return fmt.Errorf("account with id %v does not exist", id)
	}
	delete(r.data, id)
	return nil
}

func (r *AccountDb) Get(ctx context.Context, id string) (*domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if account, exist := r.data[id]; exist {
		return account, nil
	} else {
		return nil, fmt.Errorf("account with id %v does not exist", id)
	}
}

func (r *AccountDb) GetAll(ctx context.Context) ([]domain.Account, error) {
	result := make([]domain.Account, 0, len(r.data))
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, account := range r.data {
		result = append(result, *account)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("no accounts found")
	}
	return result, nil

}
