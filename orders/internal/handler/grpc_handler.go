package handler

import (
	"context"
	"log"

	pb "github.com/Akash-025/order_management_system/common/proto/gen"
	"github.com/Akash-025/order_management_system/orders/internal/service"
)

type GrpcServer struct {
	pb.UnimplementedOrdersServer
	svc service.OrderService
}


// Define interface (BEST PRACTICE)
type OrderService interface {
	CreateOrder(ctx context.Context, req *pb.OrderReq) (*pb.OrderRes, error)
}

func NewGRPCServer(svc OrderService) *GrpcServer {
	return &GrpcServer{
		svc: svc,
	}
}

func (g *GrpcServer) CreateOrder(ctx context.Context, r *pb.OrderReq) (*pb.OrderRes, error) {
	log.Println("From gRPC handler")

	return g.svc.CreateOrder(ctx, r)
}