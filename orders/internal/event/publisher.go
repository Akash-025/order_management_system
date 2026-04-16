package event

import (
	"context"
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
	pb "github.com/Akash-025/order_management_system/common/proto/gen"
)

type Publisher struct {
	channel *amqp.Channel
}

func NewPublisher(ch *amqp.Channel) *Publisher {
	return &Publisher{channel: ch}
}

// Event struct
type OrderCreatedEvent struct {
	OrderID int32  `json:"order_id"`
	Status  string `json:"status"`
}

type OrderCreatedData struct {
	OrderID string      `json:"order_id"`
	Items   []OrderItem `json:"items"`
}

type OrderItem struct {
	ItemID string `json:"item_id"`
	Qty    int    `json:"qty"`
}

// Publish method
func (p *Publisher) PublishOrderCreated(ctx context.Context, routing_key string, orderReq pb.OrderReq) error {
	event := pb.OrderReq{
		OrderId: orderReq.OrderId,
		Items: orderReq.Items,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return p.channel.PublishWithContext(
		ctx,
		"events",
		routing_key,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}