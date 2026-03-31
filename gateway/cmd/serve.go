package cmd

import (
	"fmt"
	"log"
	"net/http"

	pb "github.com/Akash-025/order_management_system/common/proto/gen"
	"github.com/Akash-025/order_management_system/gateway/config"
	"github.com/Akash-025/order_management_system/gateway/internal/handler"
	"github.com/Akash-025/order_management_system/gateway/internal/middleware"
	"github.com/Akash-025/order_management_system/gateway/utils"
)

func Serve() {

	cnf := config.GetConfig()

	mux := http.NewServeMux()

	grpc_conn, err := utils.GetgprcConnection(cnf.GRPCPort)
	if err != nil {
		log.Fatal("GRPC connection error.")
	}

	grpc_client := pb.NewOrdersClient(grpc_conn)

	// grpc_client.CreateOrder(context.Background())

	handler := handler.NewHandler(grpc_client)
	handler.RegisterRoute(mux)

	fmt.Println("Server is running on port", cnf.Port)

	final_handler := utils.ApplyMiddleware(mux, middleware.AuthMiddleware, middleware.RateLimitMiddleware, middleware.LoggingMiddleware)

	err = http.ListenAndServe(cnf.Port, final_handler)
	if err != nil {
		log.Fatal("HTTP server error.")
	}
}
