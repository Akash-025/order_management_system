// service/stock_service.go
package service

import (
	"errors"
	"log"

	"github.com/Akash-025/order_management_system/stock/internal/model"
)

type StockService struct{}

func NewStockService() *StockService {
	return &StockService{}
}

func (s *StockService) ReserveStock(items []model.OrderItem) error {

	log.Println("Checking stock...")

	for _, item := range items {
		if item.Qty > 5 { // simulate out of stock
			return errors.New("out of stock for item: " + item.ItemID)
		}
	}

	log.Println("Stock reserved successfully")
	return nil
}
