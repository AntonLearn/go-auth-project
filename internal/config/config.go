// Package config отвечает за загрузку, парсинг и валидацию конфигурационных
// параметров приложения из переменных окружения и локальных файлов сред (.env).
package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppSecret  string
	ServerPort string
	LogMode    string // Возвращаем поле, так как main.go теперь ждет его из конфига
	DB         DBConfig
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// LoadConfig автоматически ищет .env файл, загружает его и собирает структуру Config.
func LoadConfig() (*Config, error) {
	// Автоматически ищем и загружаем локальный .env файл, если он существует
	if err := godotenv.Load(); err != nil {
		// Не блокируем запуск, так как на проде переменных в .env может не быть
		log.Printf("[INIT] Предупреждение: файл .env не найден или не прочитан (%v). Используются системные env.", err)
	} else {
		log.Println("[INIT] Файл .env успешно обнаружен и загружен в окружение.")
	}

	cfg := &Config{
		AppSecret:  getEnv("APP_SECRET", "super-default-secret-key"),
		ServerPort: getEnv("APP_PORT", ":8080"),
		LogMode:    getEnv("LOG_MODE", "Both"),
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "secret"),
			Name:     getEnv("DB_NAME", "auth_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
	}

	// Валидация критически важной настройки для продакшна
	if cfg.AppSecret == "super-default-secret-key" && os.Getenv("APP_ENV") == "production" {
		return nil, fmt.Errorf("production environment requires a secure and unique APP_SECRET")
	}

	return cfg, nil
}

// DSN формирует строку подключения к PostgreSQL.
func (c *DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Name, c.SSLMode,
	)
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
