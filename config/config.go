package config

import (
	"fmt"
	"os"
)

// Config содержит все конфигурационные параметры приложения
type Config struct {
	HttpPort string // Порт для HTTP сервера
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
		return &Config{
			HttpPort: "8080", // значение по умолчанию
		}, nil
	}
	return &Config{
		HttpPort: httpPort,
	}, nil
}
