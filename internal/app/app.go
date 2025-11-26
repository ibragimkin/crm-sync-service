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
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/queue"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/sync"
	"google.golang.org/grpc"
)

func Run() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %s\n", err)
	}
	dsn := cfg.DatabaseURL
	database, err := mysqldb.ConnectWithRetry(dsn)
	if err != nil {
		log.Fatalf("Error connecting to database: %s\n", err)
	}
	err = mysqldb.Migrate(database)
	if err != nil {
		log.Fatalf("Error running migrations: %s", err)
	} else {
		log.Println("Database migration succeeded")
	}

	accountRepo := mysqldb.NewAccountRepository(database)
	integrationRepo := mysqldb.NewIntegrationRepository(database)
	contactRepo := mysqldb.NewContactRepository(database)
	accountSvc := account.NewService(accountRepo, integrationRepo)
	integrationSvc := integration.NewService(integrationRepo, accountRepo)

	amocrmClient := amocrm.NewClient(cfg.HttpTimeout)
	unisenderClient := unisender.NewClient(cfg.HttpTimeout)

	authSvc := auth.NewService(accountRepo, integrationRepo, amocrmClient)
	contactSvc := contact.NewService(accountRepo, authSvc, amocrmClient, contactRepo)
	beanstalkClient, err := beanstalk.NewSyncProducer(cfg.BeanstalkURL, cfg.BeanstalkSyncTube)
	if err != nil {
		log.Fatalf("Error creating beanstalk client: %s\n", err)
	}
	queueService := queue.NewService(beanstalkClient)
	syncSvc := sync.NewService(accountRepo, contactSvc, unisenderClient, queueService)

	grpcServer := grpc.NewServer()

	mygrpc.NewRouter(grpcServer, syncSvc)
	httpRouter := http.NewRouter(accountSvc, integrationSvc, authSvc, contactSvc, syncSvc)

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
