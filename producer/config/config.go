package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	RabbitURL  string
	Exchange   string
	RoutingKey string
	HTTPPort   string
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
		HTTPPort:   getEnv("HTTP_PORT", "3000"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
