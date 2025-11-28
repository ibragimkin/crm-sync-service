package worker

import (
	"context"
	"errors"
	"log"
	"os"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/config"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/amocrm"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/beanstalk"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/db/mysqldb"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/unisender"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/auth"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/consumer"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/contact"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/sync"
)

type Worker struct {
	pid             int // PID воркера (для логирования)
	consumerService service.Consumer
	failMaxCount    int //  Максимальное количество невыполненных задач подряд.
}

func NewWorker() *Worker {
	pid := os.Getpid()
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("WORKER[%v]: Error loading config: %s\n", pid, err)
	}

	// infrastructure:
	dsn := cfg.DatabaseURL
	database, _ := mysqldb.ConnectWithRetry(dsn)

	accountRepo := mysqldb.NewAccountRepository(database)
	integrationRepo := mysqldb.NewIntegrationRepository(database)
	contactRepo := mysqldb.NewContactRepository(database)

	amocrmClient := amocrm.NewClient(cfg.HttpTimeout)
	unisenderClient := unisender.NewClient(cfg.HttpTimeout)

	// Services:

	authSvc := auth.NewService(accountRepo, integrationRepo, amocrmClient)
	contactSvc := contact.NewService(accountRepo, authSvc, amocrmClient, contactRepo)
	syncSvc := sync.NewService(accountRepo, contactSvc, unisenderClient)

	beanstalkConsumer := beanstalk.NewConsumer(cfg.BeanstalkURL, cfg.BeanstalkSyncTube)
	consumerService := consumer.NewService(syncSvc, beanstalkConsumer)
	return &Worker{
		pid:             pid,
		consumerService: consumerService,
		failMaxCount:    cfg.WorkerMaxFail,
	}
}

// Run запускает воркера, который будет по циклу делать задачи.
func (w *Worker) Run(ctx context.Context) {
	failCount := 0 // Считает, сколько ошибок (не таймаутов) было подряд. Если будет >= failMaxCount, воркер останавливается.
	for {
		select {
		case <-ctx.Done():
			log.Printf("WORKER[%v]: context done, worker stopped running", w.pid)
			return
		default:
		}
		err := w.consumerService.DoJob(ctx)
		if err != nil {
			if errors.Is(err, service.ErrorTimeout) {
				continue
			}
			log.Printf("WORKER[%v]: error doing job: %v", w.pid, err)
			failCount++
			if failCount >= w.failMaxCount {
				log.Printf("WORKER[%v]: FAIL MAX COUNT EXCEEDED: %v.\nWorker stopped running.", w.pid, w.failMaxCount)
				return
			}
		} else {
			log.Printf("WORKER[%v]: DONE JOB", w.pid)
			failCount = 0
		}
	}
}

type JobPayload struct {
	JobType   string `json:"job_type"` // 'full_sync' - все контакты. 'contact_sync' - один контакт
	AccountId string `json:"account_id"`
	ContactId string `json:"contact_id,omitempty"`
}
