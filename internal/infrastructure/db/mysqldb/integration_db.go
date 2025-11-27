package mysqldb

import (
	"context"
	"errors"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"gorm.io/gorm"
)

// IntegrationDb - реализация репозитория интеграций с использованием GORM.
type IntegrationDb struct {
	DB *gorm.DB
}

// NewIntegrationRepository - конструктор для репозитория интеграций.
func NewIntegrationRepository(db *gorm.DB) *IntegrationDb {
	return &IntegrationDb{DB: db}
}

// Create - сохраняет новую интеграцию.
func (r *IntegrationDb) Create(ctx context.Context, integration *domain.Integration) error {
	result := r.DB.WithContext(ctx).Create(integration)
	return mapDbError(result.Error)
}

// Update - обновляет существующую интеграцию.
func (r *IntegrationDb) Update(ctx context.Context, integration *domain.Integration) error {
	result := r.DB.WithContext(ctx).Save(integration)
	return mapDbError(result.Error)
}

// Delete - удаляет интеграцию по ID.
func (r *IntegrationDb) Delete(ctx context.Context, id string) error {
	result := r.DB.WithContext(ctx).Delete(&domain.Integration{}, "id = ?", id)
	if result.RowsAffected == 0 {
		return errors.New("integration not found")
	}
	return mapDbError(result.Error)
}

// Get - возвращает интеграцию по ID.
func (r *IntegrationDb) Get(ctx context.Context, id string) (*domain.Integration, error) {
	var integration domain.Integration
	result := r.DB.WithContext(ctx).First(&integration, "id = ?", id)
	if result.Error != nil {
		return nil, mapDbError(result.Error)
	}
	return &integration, nil
}

// GetByAccountId - возвращает интеграции, связанные с аккаунтом.
func (r *IntegrationDb) GetByAccountId(ctx context.Context, accountId string) ([]domain.Integration, error) {
	var integrations []domain.Integration
	result := r.DB.WithContext(ctx).Where("account_id = ?", accountId).Find(&integrations)
	if result.Error != nil {
		return nil, mapDbError(result.Error)
	}
	return integrations, nil
}
