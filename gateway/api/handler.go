package api

import "net/http"

type handler struct {
}

func NewHandler() *handler {
	return &handler{}
}

func (h *handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from Create order handler."))
}

func (h *handler) RegisterRoute(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/Customers/", h.CreateOrder)

}
