package config

import (
	""
	"fmt"
	"os"
	"strconv"
)

// Config содержит все конфигурационные параметры приложения
type Config struct {
	HttpPort      string // Порт для HTTP сервера. По умолчанию - 8080
	Subdomain     string // Адрес профиля amocrm. Обязателен.
	AmoCRMTimeout int    // Таймаут для запросов в amocrm (в секундах). По умолчанию - 10сек.
}

// mustGetEnv получает значение обязательной переменной окружения или возвращает ошибку если она пустая
func mustGetEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("enviroment variable %s is required", key)
	}
	return value, nil
}

// LoadConfig загружает конфигурацию из переменных окружения и возвращает Config
// Возвращает ошибку если какие-то обязательные переменные не установлены
func LoadConfig() (*Config, error) {

	httpPort, err := mustGetEnv("HTTP_PORT")
	if err != nil {
		httpPort = "8080"
	}
	subdomain, err := mustGetEnv("SUBDOMAIN")
	if err != nil {
		return nil, err
	}

	timeoutStr, err := mustGetEnv("AmoCRM_TIMEOUT")
	if err != nil {
		timeoutStr = "10"
	}
	timeout, err := strconv.Atoi(timeoutStr)
	if err != nil {
		timeout = 10
	}

	return &Config{
		HttpPort:      httpPort,
		Subdomain:     subdomain,
		AmoCRMTimeout: timeout,
	}, nil
}
