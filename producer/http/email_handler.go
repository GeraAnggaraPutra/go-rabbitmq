package http

import (
	"go-rabbitmq-producer/rabbitmq"

	"github.com/gofiber/fiber/v2"
)

type EmailRequest struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func SendEmail(publisher *rabbitmq.Publisher, routingKey string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req EmailRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(
				fiber.Map{
					"error": err.Error(),
				},
			)
		}

		if err := publisher.Publish(routingKey, req); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(
				fiber.Map{
					"error": err.Error(),
				},
			)
		}

		return c.Status(fiber.StatusOK).JSON(
			fiber.Map{
				"message": "email queued successfully",
			},
		)
	}
}
