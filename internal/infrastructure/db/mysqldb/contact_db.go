package mysqldb

import (
	"context"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"gorm.io/gorm"
)

// ContactDb - реализация репозитория контактов с использованием GORM.
type ContactDb struct {
	DB *gorm.DB
}

// NewContactRepository - конструктор для репозитория контактов.
func NewContactRepository(db *gorm.DB) *ContactDb {
	return &ContactDb{DB: db}
}

// Create - сохраняет новый контакт.
func (r *ContactDb) Create(ctx context.Context, Contact *domain.Contact) error {
	result := r.DB.WithContext(ctx).Create(Contact)
	return result.Error
}

// Update - обновляет существующый контакт.
func (r *ContactDb) Update(ctx context.Context, Contact *domain.Contact) error {
	result := r.DB.WithContext(ctx).Save(Contact)
	return result.Error
}

// Get - возвращает контакт по ID.
func (r *ContactDb) Get(ctx context.Context, id string) (*domain.Contact, error) {
	var Contact domain.Contact
	result := r.DB.WithContext(ctx).First(&Contact, "id = ?", id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &Contact, nil
}

// GetByAccountId - возвращает контакты, связанные с аккаунтом.
func (r *ContactDb) GetByAccountId(ctx context.Context, accountId string) ([]domain.Contact, error) {
	var Contacts []domain.Contact
	result := r.DB.WithContext(ctx).Where("account_id = ?", accountId).Find(&Contacts)
	if result.Error != nil {
		return nil, result.Error
	}
	return Contacts, nil
}

func (r *ContactDb) Upsert(ctx context.Context, contacts []domain.Contact) error {
	result := r.DB.WithContext(ctx).Save(&contacts)
	return result.Error
}
