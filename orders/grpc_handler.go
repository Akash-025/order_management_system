package main

import (
	"context"
	"log"

	pb "github.com/Akash-025/order_management_system/common/proto/gen"
)

type grpcServer struct {
	pb.UnimplementedOrdersServer
}

func NewGRPCServer() grpcServer {
	return grpcServer{}
}

func (g *grpcServer) CreateOrder(ctx context.Context, r *pb.OrderReq) (*pb.OrderRes, error) {

	log.Println("From grpc create order handler.")
	return nil, nil
}