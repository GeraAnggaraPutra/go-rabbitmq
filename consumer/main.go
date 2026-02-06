package main

import (
	"log"

	"go-rabbitmq-consumer/config"
	"go-rabbitmq-consumer/rabbitmq"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	cfg := config.Load()

	conn, err := amqp.Dial(cfg.RabbitURL)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	log.Println("consumer started")

	if err := rabbitmq.Start(conn, cfg); err != nil {
		log.Fatal(err)
	}
}
