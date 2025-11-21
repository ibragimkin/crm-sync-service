package in_memory_db

import (
	"context"
	"fmt"
	"sync"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
)

type IntegrationDb struct {
	mu   sync.RWMutex
	data map[string]*domain.Integration
}

func NewIntegrationRepository() *IntegrationDb {
	return &IntegrationDb{
		data: make(map[string]*domain.Integration),
	}
}

func (r *IntegrationDb) Create(ctx context.Context, integration *domain.Integration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exist := r.data[integration.ID]; exist {
		return fmt.Errorf("integration with id %v already exists", integration.ID)
	}
	r.data[integration.ID] = integration
	return nil
}

func (r *IntegrationDb) Update(ctx context.Context, integration *domain.Integration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exist := r.data[integration.ID]; !exist {
		return fmt.Errorf("integration with id %v does not exist", integration.ID)
	}
	r.data[integration.ID] = integration
	return nil
}

func (r *IntegrationDb) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exist := r.data[id]; !exist {
		return fmt.Errorf("integration with id %v does not exist", id)
	}
	delete(r.data, id)
	return nil
}

func (r *IntegrationDb) Get(ctx context.Context, id string) (*domain.Integration, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if integration, exist := r.data[id]; exist {
		return integration, nil
	} else {
		return nil, fmt.Errorf("integration with id %v does not exist", id)
	}
}

// TODO: В случае высокой нагрузки на сервис оптимизирую под время выполнения O(1). (сейчас проходим по всей мапе и проверяем каждое значение)
func (r *IntegrationDb) GetByAccountId(ctx context.Context, accountId string) ([]domain.Integration, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]domain.Integration, 0)
	for _, integration := range r.data {
		if integration.AccountID == accountId {
			result = append(result, *integration)
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("no integrations for account %v", accountId)
	}
	return result, nil
}
