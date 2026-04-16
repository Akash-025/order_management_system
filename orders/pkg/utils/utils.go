package utils

import (
	"net"
)

func GetgprcServerConnection(port string) (*net.Listener, error) {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		return nil,err
	}
	return &lis, nil
}
