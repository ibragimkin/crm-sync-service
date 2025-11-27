package mysqldb

import (
	"context"
	"errors"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"gorm.io/gorm"
)

// AccountDb - реализация репозитория аккаунтов с использованием GORM.
type AccountDb struct {
	DB *gorm.DB
}

// NewAccountRepository - конструктор для репозитория аккаунтов.
func NewAccountRepository(db *gorm.DB) *AccountDb {
	return &AccountDb{DB: db}
}

// Create - сохраняет новый аккаунт.
func (r *AccountDb) Create(ctx context.Context, account *domain.Account) error {
	result := r.DB.WithContext(ctx).Create(account)
	if result.Error != nil {
		return mapDbError(result.Error)
	}
	return nil
}

// Update - обновляет существующий аккаунт.
func (r *AccountDb) Update(ctx context.Context, account *domain.Account) error {
	result := r.DB.WithContext(ctx).Save(account)

	if result.Error != nil {
		return mapDbError(result.Error)
	}

	if result.RowsAffected == 0 {
		return mapDbError(result.Error)
	}

	return nil
}

// Delete - удаляет аккаунт по ID.
func (r *AccountDb) Delete(ctx context.Context, id string) error {
	result := r.DB.WithContext(ctx).Delete(&domain.Account{}, "id = ?", id)

	if result.Error != nil {
		return mapDbError(result.Error)
	}

	if result.RowsAffected == 0 {
		return mapDbError(result.Error)
	}

	return nil
}

// Get - возвращает аккаунт по ID.
func (r *AccountDb) Get(ctx context.Context, id string) (*domain.Account, error) {
	var account domain.Account
	result := r.DB.WithContext(ctx).First(&account, "id = ?", id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, mapDbError(result.Error)
		}
		return nil, mapDbError(result.Error)
	}

	return &account, nil
}

// GetAll - возвращает список всех аккаунтов.
func (r *AccountDb) GetAll(ctx context.Context) ([]domain.Account, error) {
	var accounts []domain.Account
	result := r.DB.WithContext(ctx).Find(&accounts)

	if result.Error != nil {
		return nil, mapDbError(result.Error)
	}

	return accounts, nil
}
