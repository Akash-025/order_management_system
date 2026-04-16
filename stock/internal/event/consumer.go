package event

import (
	"context"
	"encoding/json"
	"log"

	"github.com/Akash-025/order_management_system/stock/internal/handler"
	"github.com/Akash-025/order_management_system/stock/internal/model"
	amqp "github.com/rabbitmq/amqp091-go"
)

// same event struct (IMPORTANT: must match publisher)
type OrderCreatedEvent struct {
	OrderID int32  `json:"order_id"`
	Status  string `json:"status"`
}

type Consumer struct {
	channel       *amqp.Channel
	queue         string
	stock_handler *handler.StockHandler
}

func NewConsumer(ch *amqp.Channel, queue string, stock_handler *handler.StockHandler) *Consumer {
	return &Consumer{
		channel: ch,
		queue:   queue,
		stock_handler: stock_handler,
	}
}

func (c *Consumer) Start(ctx context.Context) error {

	// 1. Declare exchange (must match publisher)
	err := c.channel.ExchangeDeclare(
		"events", // exchange name
		"topic",
		true, // durable
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// 2. Declare queue
	q, err := c.channel.QueueDeclare(
		c.queue, // "stock.queue"
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// 3. Bind queue to routing key
	err = c.channel.QueueBind(
		q.Name,
		"order.*", // routing key
		"events",  // exchange
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// 4. Consume messages
	msgs, err := c.channel.Consume(
		q.Name,
		"",
		false, // manual ACK (IMPORTANT 🔥)
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	log.Println("Stock service listening for order.created...")

	// 5. Process messages
	go func() {
		for msg := range msgs {

			var event model.OrderCreatedData
			err := json.Unmarshal(msg.Body, &event)
			if err != nil {
				log.Println("Failed to decode message:", err)
				msg.Nack(false, false) // discard bad message
				continue
			}

			// 👉 Business logic (reduce stock)
			log.Println("Reducing stock for Order:", event.OrderID)

			c.stock_handler.HandleOrderCreated(event)

			// TODO: call service layer
			// stockService.ReduceStock(event.OrderID)

			// ✅ Acknowledge after success
			msg.Ack(false)
		}
	}()

	return nil
}
