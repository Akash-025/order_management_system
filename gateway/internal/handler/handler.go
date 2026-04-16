package handler

import (
	"encoding/json"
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
	//var req pb.OrderReq
	var req pb.OrderReq
	err := json.NewDecoder(r.Body).Decode(&req)
	log.Println("order id:", req.OrderId)
	res, err := h.grpc_client.CreateOrder(r.Context(), &pb.OrderReq{
		OrderId: req.OrderId,
		Items: req.Items,
	})
	if err != nil {
		http.Error(w, "gRPC error", http.StatusInternalServerError)
		log.Println("grpc error:", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *handler) RegisterRoute(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/Customers/", h.CreateOrder)

}
