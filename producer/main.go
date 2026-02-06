package main

import (
	"log"

	"go-rabbitmq-producer/config"
	httpHandler "go-rabbitmq-producer/http"
	"go-rabbitmq-producer/rabbitmq"

	"github.com/gofiber/fiber/v2"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	cfg := config.Load()

	conn, err := amqp.Dial(cfg.RabbitURL)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	publisher, err := rabbitmq.NewPublisher(conn, cfg.Exchange)
	if err != nil {
		log.Fatal(err)
	}

	app := fiber.New()
	app.Post("/send-email", httpHandler.SendEmail(publisher, cfg.RoutingKey))

	log.Fatal(app.Listen(":" + cfg.HTTPPort))
}
