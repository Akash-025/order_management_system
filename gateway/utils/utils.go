package utils

import (
	"net/http"

	"google.golang.org/grpc"
)

func GetgprcConnection(addr string) (*grpc.ClientConn, error) {
	conn, err := grpc.Dial("localhost:8000", grpc.WithInsecure())
	if err != nil {
		return nil, err
	}
	return conn, nil
}

type Middleware func(http.Handler) http.Handler

func ApplyMiddleware(h http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}
