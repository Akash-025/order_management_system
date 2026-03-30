package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	pb "github.com/Akash-025/order_management_system/common/proto/gen"
)

type handler struct {
	grpc_client pb.OrdersClient
}

func NewHandler(g pb.OrdersClient) *handler {
	return &handler{
		grpc_client: g,
	}
}

func (h *handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from Create order handler."))
	// var orderId int32
	// err := json.NewDecoder(r.Body).Decode(&orderId)
	// if err != nil {
	// 	log.Fatal("Decoding error for order id")
	// }
	res, err := h.grpc_client.CreateOrder(r.Context(), &pb.OrderReq{OrderId: 1234})
	fmt.Println("RES:", res)
	if err != nil {
		log.Fatal("grpc error:", err)
	}
	
	w.Write([]byte("Response from grpc server(create order):"))
	json.NewEncoder(w).Encode(res)
	log.Fatal("After grpc call")
}

func (h *handler) RegisterRoute(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/Customers/", h.CreateOrder)

}
