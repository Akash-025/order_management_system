package service

import (
	"context"
	pb "github.com/Akash-025/order_management_system/common/proto/gen"
	"github.com/Akash-025/order_management_system/orders/internal/model"
	"github.com/Akash-025/order_management_system/orders/internal/handler"
)

type service struct {
	store model.OrdersStore
	g_server     handler.GrpcServer
}

func NewService(store model.OrdersStore, g_server handler.GrpcServer) *service {
	return &service{
		store: store,
		g_server: g_server,
	}
}

func (s *service) CreateOrder(context context.Context) error {
	s.g_server.CreateOrder(context, &pb.OrderReq{})
	return nil
}
