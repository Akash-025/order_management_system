package main

import (
	"context"
	pb "github.com/Akash-025/order_management_system/common/proto/gen"
)

type service struct {
	store OrdersStore
	g_server     grpcServer
}

func NewService(store OrdersStore, g_server grpcServer) *service {
	return &service{
		store: store,
		g_server: g_server,
	}
}

func (s *service) CreateOrder(context context.Context) error {
	s.g_server.CreateOrder(context, &pb.OrderReq{})
	return nil
}
