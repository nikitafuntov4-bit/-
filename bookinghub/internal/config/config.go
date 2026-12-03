package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port        string
	DatabaseURL string
	RabbitURL   string
	JWTSecret   string
	UploadDir   string
}

func Load() Config {
	return Config{
		getEnv("PORT", "8080"),
		getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/bookinghub?sslmode=disable"),
		getEnv("RABBIT_URL", "amqp://guest:guest@localhost:5672/"),
		getEnv("JWT_SECRET", "dev-secret-change-me"),
		getEnv("UPLOAD_DIR", "./uploads"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func GetIntEnv(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
