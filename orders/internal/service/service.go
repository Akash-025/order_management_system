package service

import (
	"context"
	"log"

	pb "github.com/Akash-025/order_management_system/common/proto/gen"
	"github.com/Akash-025/order_management_system/orders/internal/event"
	"github.com/Akash-025/order_management_system/orders/internal/model"
)

type OrderService interface {
	CreateOrder(ctx context.Context, req *pb.OrderReq) (*pb.OrderRes, error)
}

type service struct {
	store     model.OrdersStore
	publisher *event.Publisher
}

func NewService(store model.OrdersStore, publisher *event.Publisher) OrderService {
	return &service{
		store:     store,
		publisher: publisher,
	}
}

func (s *service) CreateOrder(ctx context.Context, req *pb.OrderReq) (*pb.OrderRes, error) {

	log.Println("From service layer")

	// TODO: Save to DB using repository
	err := s.store.Create(ctx)
	if err != nil {
		return nil, err
	}

	err = s.publisher.PublishOrderCreated(ctx, "order.created", pb.OrderReq{
		OrderId: req.OrderId,
		Items: req.Items,
	})
	if err != nil {
		return nil, err
	}

	log.Println("Order created and Event published")

	return &pb.OrderRes{
		OrderId: req.OrderId,
	}, nil
}
