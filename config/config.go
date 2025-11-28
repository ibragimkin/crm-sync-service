package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/hashicorp/go-multierror"
)

// Config содержит все конфигурационные параметры приложения
type Config struct {
	HttpPort          string // Порт для HTTP сервера. По умолчанию - 8080
	HttpTimeout       int    // Таймаут для запросов в amocrm (в секундах). По умолчанию - 10сек.
	DatabaseURL       string // URL для подключения к базе данных
	GRPCPort          string // Порт для gRPC сервера. По умолчанию - 8091
	BeanstalkURL      string // URL для подключения к beanstalk.
	BeanstalkSyncTube string // Название канала в beanstalk.
	WorkerMaxFail     int    // Макс. кол-во подряд ошибок выполнения задач у воркера. По умолчанию - 5.
}

// mustGetEnv получает значение обязательной переменной окружения или возвращает ошибку если она пустая
func mustGetEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("enviroment variable %s is required", key)
	}
	return value, nil
}

func optionalGetEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Printf("environment variable %s is not provided, using default value=%v", key, defaultValue)
		return defaultValue
	}
	return value
}

// LoadConfig загружает конфигурацию из переменных окружения и возвращает Config
// Возвращает ошибку если какие-то обязательные переменные не установлены
func LoadConfig() (*Config, error) {
	errs := &multierror.Error{}

	httpPort := optionalGetEnv("HTTP_PORT", "8080")
	grpcPort := optionalGetEnv("GRPC_PORT", "8080")

	timeoutStr := optionalGetEnv("HTTP_TIMEOUT", "10")
	timeout, err := strconv.Atoi(timeoutStr)
	if err != nil {
		errs = multierror.Append(errs, err)
	}

	db, err := mustGetEnv("DATABASE_URL")
	if err != nil {
		errs = multierror.Append(errs, err)
	}

	beanstalkUrl, err := mustGetEnv("BEANSTALK_URL")
	if err != nil {
		errs = multierror.Append(errs, err)
	}

	beanstalkSyncTube := optionalGetEnv("BEANSTALK_SYNC_TUBE", "sync_contacts")

	workerMaxFailStr := optionalGetEnv("WORKER_MAX_FAIL", "5")
	workerMaxFail, err := strconv.Atoi(workerMaxFailStr)
	if err != nil {
		errs = multierror.Append(errs, err)
	}
	
	if errs != nil && errs.Len() > 0 {
		log.Fatalf("failed to get enviromental variables: %s", errs.Error())
	}

	return &Config{
		HttpPort:          httpPort,
		HttpTimeout:       timeout,
		DatabaseURL:       db,
		GRPCPort:          grpcPort,
		BeanstalkURL:      beanstalkUrl,
		BeanstalkSyncTube: beanstalkSyncTube,
		WorkerMaxFail:     workerMaxFail,
	}, nil
}
