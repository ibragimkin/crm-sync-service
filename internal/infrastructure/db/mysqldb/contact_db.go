package mysqldb

import (
	"context"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
func (r *ContactDb) Create(ctx context.Context, contact *domain.Contact) error {
	result := r.DB.WithContext(ctx).Create(contact)
	return mapDbError(result.Error)

}

// Update - обновляет существующый контакт.
func (r *ContactDb) Update(ctx context.Context, contact *domain.Contact) error {
	result := r.DB.WithContext(ctx).
		Model(&domain.Contact{}).
		Where("id = ?", contact.ID).
		Updates(contact)

	return mapDbError(result.Error)
}

// Get - возвращает контакт по ID.
func (r *ContactDb) Get(ctx context.Context, id string) (*domain.Contact, error) {
	var contact domain.Contact
	result := r.DB.WithContext(ctx).First(&contact, "id = ?", id)
	if result.Error != nil {
		return nil, mapDbError(result.Error)
	}
	return &contact, nil
}

// GetByAccountId - возвращает контакты, связанные с аккаунтом.
func (r *ContactDb) GetByAccountId(ctx context.Context, accountId string) ([]domain.Contact, error) {
	var contacts []domain.Contact
	result := r.DB.WithContext(ctx).Where("account_id = ?", accountId).Find(&contacts)
	if result.Error != nil {
		return nil, mapDbError(result.Error)
	}
	return contacts, nil
}

func (r *ContactDb) Upsert(ctx context.Context, contacts []domain.Contact) error {
	result := r.DB.WithContext(ctx).Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&contacts)

	return mapDbError(result.Error)
}
