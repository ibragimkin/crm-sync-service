package main

import (
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/config"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/controller/http"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/amocrm"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/db"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/account"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/auth"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/integration"
	"log"
	nethttp "net/http"
	"time"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %s\n", err)
	}
	accountRepo := db.NewAccountRepository()
	integrationRepo := db.NewIntegrationRepository()

	accountSvc := account.NewService(accountRepo, integrationRepo)
	integrationSvc := integration.NewService(integrationRepo, accountRepo)

	amocrmClient := amocrm.NewClient(&nethttp.Client{
		Timeout: 10 * time.Second,
	}, "testibrkindarov.amocrm.ru")

	authSvc := auth.NewService(accountRepo, integrationRepo, amocrmClient)
	router := http.NewRouter(accountSvc, integrationSvc, authSvc)

	log.Println("HTTP server running on :" + cfg.HttpPort)

	if err := nethttp.ListenAndServe(":"+cfg.HttpPort, router); err != nil {
		log.Fatal(err)
	}
}
