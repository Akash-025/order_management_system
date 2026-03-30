package main

import (
	"fmt"
	"log"
	"net/http"

	pb "github.com/Akash-025/order_management_system/common/proto/gen"
	"github.com/Akash-025/order_management_system/orders/utils"
	"google.golang.org/grpc"
)

func main() {

	cnf := GetConfig()
	str := NewStore()

	grpc_listener, err := utils.GetgprcServerConnection(cnf.Port)
	if err != nil {
		log.Fatal("GRPC Connection error")
	}

	g_server := NewGRPCServer()
	grpc_server := grpc.NewServer()
	pb.RegisterOrdersServer(grpc_server, &g_server)

	_ = NewService(str, g_server)
	//svc.CreateOrder(context.Background())

	fmt.Println("GRPC is listening on port:", cnf.Port)
	err = grpc_server.Serve(*grpc_listener)
	if err != nil {
		log.Fatal("GRPC Listening error")
	}

	mux := http.NewServeMux()

	fmt.Println("Server is running on port", cnf.Port)
	err = http.ListenAndServe(cnf.Port, mux)
	if err != nil {
		log.Fatal("Server starting error.")
	}

}
