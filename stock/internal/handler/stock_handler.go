// handler/stock_handler.go
package handler

import (
	"log"

	"github.com/Akash-025/order_management_system/stock/internal/model"
	"github.com/Akash-025/order_management_system/stock/internal/service"
)

type StockHandler struct {
	service *service.StockService
}

func NewStockHandler(s *service.StockService) *StockHandler {
	return &StockHandler{service: s}
}

func (h *StockHandler) HandleOrderCreated(data model.OrderCreatedData) error {

	log.Println("Handling order.created event")

	err := h.service.ReserveStock(data.Items)
	if err != nil {
		log.Println("Stock failed:", err)
		return err
	}

	log.Println("Stock success for order:", data.OrderID)
	return nil
}
