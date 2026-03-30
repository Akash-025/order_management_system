package handler

import (
	"context"
	"log"

	pb "github.com/Akash-025/order_management_system/common/proto/gen"
)

type GrpcServer struct {
	pb.UnimplementedOrdersServer
}

func NewGRPCServer() GrpcServer {
	return GrpcServer{}
}

func (g *GrpcServer) CreateOrder(ctx context.Context, r *pb.OrderReq) (*pb.OrderRes, error) {

	log.Println("From grpc create order handler.")
	return nil, nil
}