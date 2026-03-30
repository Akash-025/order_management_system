package utils
import "google.golang.org/grpc"

func GetgprcConnection(addr string) (*grpc.ClientConn, error) {
	conn, err := grpc.Dial("localhost:8000", grpc.WithInsecure())
	if err != nil {
		return nil, err
	}
	return conn, nil
}
