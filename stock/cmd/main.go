package main

import (
	"context"
	"log"

	"github.com/Akash-025/order_management_system/stock/internal/event"
	"github.com/Akash-025/order_management_system/stock/internal/handler"
	"github.com/Akash-025/order_management_system/stock/internal/service"
)

func main() {

	// 1. RabbitMQ connection
	client := event.GetClient("amqp://guest:guest@localhost:5672/")
	ch, _ := client.CreateChannel()
	defer ch.Close()

	stockService := service.NewStockService()
	stockHandler := handler.NewStockHandler(stockService)

	// 2. Create consumer
	consumer := event.NewConsumer(ch, "stock.queue", stockHandler)

	// 3. Start consuming
	err := consumer.Start(context.Background())
	if err != nil {
		log.Fatal("Consumer error:", err)
	}


	// 4. Block forever
	select {}
}
