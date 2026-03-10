package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
)

func main() {

	cnf := GetConfig()
	str := NewStore()
	svc := NewService(str)
	svc.CreateOrder(context.Background())

	mux := http.NewServeMux()

	fmt.Println("Server is running on port", cnf.Port)
	err := http.ListenAndServe(cnf.Port, mux)
	if err != nil {
		log.Fatal("Server starting error.")
	}

}