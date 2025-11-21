package main

import (
	"log"
	nethttp "net/http"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/config"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/controller/http"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/amocrm"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/db/mysqldb"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/account"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/auth"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/contact"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/integration"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %s\n", err)
	}
	dsn := cfg.DatabaseURL
	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	err = mysqldb.Migrate(database)
	if err != nil {
		log.Fatalf("Error running migrations: %s", err)
	} else {
		log.Println("Database migration succeeded")
	}

	accountRepo := mysqldb.NewAccountRepository(database)
	integrationRepo := mysqldb.NewIntegrationRepository(database)

	accountSvc := account.NewService(accountRepo, integrationRepo)
	integrationSvc := integration.NewService(integrationRepo, accountRepo)

	amocrmClient := amocrm.NewClient(cfg.AmoCRMTimeout, cfg.Subdomain)

	authSvc := auth.NewService(accountRepo, integrationRepo, amocrmClient)
	contactSvc := contact.NewService(accountRepo, authSvc, amocrmClient)
	router := http.NewRouter(accountSvc, integrationSvc, authSvc, contactSvc)

	log.Println("HTTP server running on :" + cfg.HttpPort)

	if err := nethttp.ListenAndServe(":"+cfg.HttpPort, router); err != nil {
		log.Fatal(err)
	}
}
