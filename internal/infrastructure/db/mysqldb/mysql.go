package mysqldb

import (
	"errors"
	"fmt"
	"log"
	"time"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ConnectWithRetry - подключается к БД. Если не получается подключиться, делает 5 ретраев до успешного подключения.
func ConnectWithRetry(dsn string) (*gorm.DB, error) {
	attempts := 5
	delay := time.Second * 5
	var db *gorm.DB
	var err error
	for i := 0; i < attempts; i++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			DisableForeignKeyConstraintWhenMigrating: true,
		})
		if err == nil {
			sqlDB, err2 := db.DB()
			if err2 == nil {
				pingErr := sqlDB.Ping()
				if pingErr == nil {
					return db, nil
				}
				err = pingErr
			} else {
				err = err2
			}
		}

		log.Printf("failed to connect to db (attempt %d/%d): %v", i+1, attempts+1, err)

		time.Sleep(delay)
	}
	log.Fatalf("failed to connect to db\n  db url: %s\n  error: %v", dsn, err)
	return nil, err
}

// Migrate выполняет автоматическую миграцию.
func Migrate(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("db is nil")
	}

	return db.AutoMigrate(
		&domain.Account{},
		&domain.Integration{},
		&domain.Contact{},
	)
}

func mapDbError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("%w: ", service.ErrorNotFound)
	}

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return fmt.Errorf("%w: ", service.ErrorConflict)
	}

	return err
}
