package command

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Akash-025/order_management_system/gateway/api"
	"github.com/Akash-025/order_management_system/gateway/config"
)

func Serve() {

	cnf := config.GetConfig()

	mux := http.NewServeMux()

	handler := api.NewHandler()
	handler.RegisterRoute(mux)

	fmt.Println("Server is running on port", cnf.Port)

	err := http.ListenAndServe(cnf.Port, mux)
	if err != nil {
		log.Fatal("HTTP server error.")
	}
}
