package main

import (
	"context"
	"log"

	"api-gateway/client"
	"helper-service/proto"

	"google.golang.org/grpc/metadata"
)

func main() {
	helperClient, conn := client.NewHelperClient()
	defer conn.Close()

	req := &proto.Request{
		MethodName: "CreateUser",
		Payload:    []byte(`{"name":"Alice"}`),
	}

	md := metadata.Pairs(
		"x-request-id", "req-12345",
		"x-correlation-id", "corr-abcde",
	)

	ctx := metadata.NewOutgoingContext(context.Background(), md)

	resp, err := helperClient.Process(ctx, req)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Response from helper-service:", string(resp.Payload))
}
