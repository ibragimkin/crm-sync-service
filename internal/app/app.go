package app

import (
	"fmt"
	"log"
	"net"
	nethttp "net/http"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/config"
	mygrpc "git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/controller/grpc"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/controller/http"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/amocrm"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/beanstalk"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/db/mysqldb"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/unisender"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/account"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/auth"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/contact"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/integration"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/producer"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/sync"
	"google.golang.org/grpc"
)

func Run() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %s\n", err)
	}

	// infrastructure:
	dsn := cfg.DatabaseURL
	database, _ := mysqldb.ConnectWithRetry(dsn)
	_ = mysqldb.Migrate(database)

	accountRepo := mysqldb.NewAccountRepository(database)
	integrationRepo := mysqldb.NewIntegrationRepository(database)
	contactRepo := mysqldb.NewContactRepository(database)

	amocrmClient := amocrm.NewClient(cfg.HttpTimeout)
	unisenderClient := unisender.NewClient(cfg.HttpTimeout)
	beanstalkClient := beanstalk.NewSyncProducer(cfg.BeanstalkURL, cfg.BeanstalkSyncTube)

	// Services:
	accountSvc := account.NewService(accountRepo, integrationRepo)
	integrationSvc := integration.NewService(integrationRepo, accountRepo)
	authSvc := auth.NewService(accountRepo, integrationRepo, amocrmClient)
	contactSvc := contact.NewService(accountRepo, authSvc, amocrmClient, contactRepo)
	queueService := producer.NewService(contactSvc, beanstalkClient)
	syncSvc := sync.NewService(accountRepo, contactSvc, unisenderClient)

	// Controllers:
	grpcServer := grpc.NewServer()

	mygrpc.NewRouter(grpcServer, syncSvc)
	httpRouter := http.NewRouter(accountSvc, integrationSvc, authSvc, contactSvc, syncSvc, queueService)

	errCh := make(chan error, 2)

	// gRPC
	go func() {
		lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
		if err != nil {
			errCh <- fmt.Errorf("gRPC listen error: %w", err)
			return
		}

		log.Println("gRPC server running on :" + cfg.GRPCPort)
		if err := grpcServer.Serve(lis); err != nil {
			errCh <- fmt.Errorf("gRPC serve error: %w", err)
			return
		}
	}()

	// HTTP
	go func() {
		log.Println("HTTP server running on :" + cfg.HttpPort)
		if err := nethttp.ListenAndServe(":"+cfg.HttpPort, httpRouter); err != nil {
			errCh <- fmt.Errorf("HTTP server error: %w", err)
			return
		}
	}()

	log.Fatal(<-errCh)
}
