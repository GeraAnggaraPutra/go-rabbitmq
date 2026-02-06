package rabbitmq

import (
	"log"

	"go-rabbitmq-consumer/config"
	"go-rabbitmq-consumer/worker"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	DLX         = "email_dlx"
	DLQ         = "email_dlq"
	DLQ_ROUTING = "email.dead"
)

func Start(conn *amqp.Connection, cfg config.Config) (err error) {
	ch, err := conn.Channel()
	if err != nil {
		return
	}

	// MAIN EXCHANGE
	if err = ch.ExchangeDeclare(
		cfg.Exchange,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return
	}

	// DLX
	if err = ch.ExchangeDeclare(
		DLX,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return
	}

	// MAIN QUEUE (WITH DLX)
	args := amqp.Table{
		"x-dead-letter-exchange":    DLX,
		"x-dead-letter-routing-key": DLQ_ROUTING,
	}

	if _, err = ch.QueueDeclare(
		cfg.Queue,
		true,
		false,
		false,
		false,
		args,
	); err != nil {
		return
	}

	if err = ch.QueueBind(
		cfg.Queue,
		cfg.RoutingKey,
		cfg.Exchange,
		false,
		nil,
	); err != nil {
		return
	}

	// DLQ QUEUE
	if _, err = ch.QueueDeclare(
		DLQ,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return
	}

	if err = ch.QueueBind(
		DLQ,
		DLQ_ROUTING,
		DLX,
		false,
		nil,
	); err != nil {
		return
	}

	msgs, err := ch.Consume(
		cfg.Queue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return
	}

	sem := make(chan struct{}, cfg.Workers)

	for msg := range msgs {
		sem <- struct{}{}

		go func(m amqp.Delivery) {
			defer func() { <-sem }()

			if err := worker.Process(m.Body); err != nil {
				log.Println("FAILED → DLQ")
				m.Nack(false, false)
				return
			}

			m.Ack(false)
		}(msg)
	}

	return
}
