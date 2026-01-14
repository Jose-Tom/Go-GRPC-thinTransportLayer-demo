package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	"helper-service/proto"
	"helper-service/service"

	
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	proto.RegisterHelperServiceServer(
		grpcServer,
		&service.Handler{},
	)

	log.Println("Helper Service running on :50051")
	grpcServer.Serve(lis)
}
