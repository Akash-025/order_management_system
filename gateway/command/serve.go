package command

import (
	"fmt"
	"log"
	"net/http"

	pb "github.com/Akash-025/order_management_system/common/proto/gen"
	"github.com/Akash-025/order_management_system/gateway/api"
	"github.com/Akash-025/order_management_system/gateway/config"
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

	handler := api.NewHandler(grpc_client)
	handler.RegisterRoute(mux)

	fmt.Println("Server is running on port", cnf.Port)

	err = http.ListenAndServe(cnf.Port, mux)
	if err != nil {
		log.Fatal("HTTP server error.")
	}
}
