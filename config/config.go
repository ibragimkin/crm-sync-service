package config

import (
	""
	"fmt"
	"os"
)

// Config содержит все конфигурационные параметры приложения
type Config struct {
	HttpPort  string // Порт для HTTP сервера
	Subdomain string // Адрес профиля amocrm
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
	return &Config{
		HttpPort:  httpPort,
		Subdomain: subdomain,
	}, nil
}
