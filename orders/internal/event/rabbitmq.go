package event

import (
	"log"

	"github.com/rabbitmq/amqp091-go"
)

func NewRabbitMQConnection(url string) *amqp091.Channel {
	conn, err := amqp091.Dial(url)
	if err != nil {
		log.Fatal("Failed to connect RabbitMQ:", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal("Failed to open channel:", err)
	}

	// Declare exchange (idempotent)
	err = ch.ExchangeDeclare(
		"events", // exchange name
		"topic",
		true,  // durable
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Exchange declare failed:", err)
	}


	return  ch
}
