package worker

import (
	"encoding/json"
	"log"
)

type Email struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func Process(body []byte) error {
	var email Email
	if err := json.Unmarshal(body, &email); err != nil {
		return err
	}

	log.Printf(
		"[EMAIL] to=%s subject=%s body=%s\n",
		email.To,
		email.Subject,
		email.Body,
	)

	return nil
}
