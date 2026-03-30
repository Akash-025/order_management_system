package utils

import (
	"net"
)

func GetgprcServerConnection(addr string) (*net.Listener, error) {
	lis, err := net.Listen("tcp", ":8000")
	if err != nil {
		return nil,err
	}
	return &lis, nil
}
