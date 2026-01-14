package client

import (
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"helper-service/proto"
)

func NewHelperClient() (proto.HelperServiceClient, *grpc.ClientConn) {
	conn, err := grpc.Dial(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal(err)
	}

	return proto.NewHelperServiceClient(conn), conn
}
