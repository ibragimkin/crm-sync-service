package mysqldb

import (
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"gorm.io/gorm"
)

// Migrate выполняет автоматическую миграцию.
func Migrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&domain.Account{},     // Миграция для Account
		&domain.Integration{}, // Миграция для Integration
	)
	return err
}
