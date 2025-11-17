package main

import (
	"account-service/config"
	"account-service/internal/application/service/account"
	"account-service/internal/application/service/integration"
	"account-service/internal/controller/http"
	"account-service/internal/infrastructure/db"
	"log"
	nethttp "net/http"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		cfg = &config.Config{}
		cfg.HttpPort = "8080"
	}
	accountRepo := db.NewAccountRepository()
	integrationRepo := db.NewIntegrationRepository()

	accountSvc := account.NewService(accountRepo, integrationRepo)
	integrationSvc := integration.NewService(integrationRepo, accountRepo)

	router := http.NewRouter(accountSvc, integrationSvc)

	log.Println("HTTP server running on :" + cfg.HttpPort)

	if err := nethttp.ListenAndServe(":"+cfg.HttpPort, router); err != nil {
		log.Fatal(err)
	}
}
