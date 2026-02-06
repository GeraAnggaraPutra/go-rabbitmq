package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	RabbitURL  string
	Exchange   string
	RoutingKey string
	Queue      string
	Workers    int
}

func Load() Config {
	err := godotenv.Load()
	if err != nil {
		_ = godotenv.Load("../.env")
	}

	return Config{
		RabbitURL:  getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		Exchange:   getEnv("RABBITMQ_EXCHANGE", "email_exchange"),
		RoutingKey: getEnv("RABBITMQ_ROUTING_KEY", "email.send"),
		Queue:      getEnv("RABBITMQ_QUEUE", "email_queue"),
		Workers:    getEnvInt("WORKER_COUNT", 5),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}

	return fallback
}
