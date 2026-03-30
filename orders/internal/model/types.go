package model

import "context"

type OrdersService interface {
	CreateOrder(context context.Context) error
}

type OrdersStore interface{
	Create(context context.Context) error
}