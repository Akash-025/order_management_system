// model/event.go
package model

type Event struct {
	EventType string      `json:"event_type"`
	Data      interface{} `json:"data"`
}

type OrderCreatedData struct {
	OrderID string      `json:"order_id"`
	Items   []OrderItem `json:"items"`
}

type OrderItem struct {
	ItemID string `json:"item_id"`
	Qty    int    `json:"qty"`
}