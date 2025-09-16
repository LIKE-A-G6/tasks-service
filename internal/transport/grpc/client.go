package grpc

import (
	userpb "github.com/LIKE-A-G6/project-protos/proto/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewUserClient(addr string) (userpb.UserServiceClient, *grpc.ClientConn, error) {
	// Создание gRPC-соединения с отключённой безопасностью
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	// Создание клиента UserService
	client := userpb.NewUserServiceClient(conn)
	return client, conn, nil
}
