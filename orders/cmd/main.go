package main

import (
	"log"

	pb "github.com/Akash-025/order_management_system/common/proto/gen"
	"github.com/Akash-025/order_management_system/orders/config"
	"github.com/Akash-025/order_management_system/orders/internal/event"
	"github.com/Akash-025/order_management_system/orders/internal/handler"
	"github.com/Akash-025/order_management_system/orders/internal/repository"
	"github.com/Akash-025/order_management_system/orders/internal/service"
	"github.com/Akash-025/order_management_system/orders/pkg/utils"
	"google.golang.org/grpc"
)

func main() {

	cnf := config.GetConfig()

	grpc_listener, err := utils.GetgprcServerConnection(cnf.Port)
	if err != nil {
		log.Fatal("Failed to listen:", err)
	}

	// 1. Init repository
	store := repository.NewStore()
	
    // RabbitMQ setup
	ch := event.NewRabbitMQConnection("amqp://guest:guest@localhost:5672/")
	defer ch.Close()

	publisher := event.NewPublisher(ch)

	// 2. Init service
	svc := service.NewService(store, publisher)

	// 3. Init handler (inject service)
	grpcHandler := handler.NewGRPCServer(svc)

	// 4. Create gRPC server
	grpcServer := grpc.NewServer()

	// 5. Register service
	pb.RegisterOrdersServer(grpcServer, grpcHandler)

	log.Println("Order Service running on port ", cnf.Port)

	// 7. Serve
	if err := grpcServer.Serve(*grpc_listener); err != nil {
		log.Fatal("Failed to serve:", err)
	}
}
