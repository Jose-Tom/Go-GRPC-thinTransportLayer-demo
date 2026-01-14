package service

import (
	"context"
	"log"

	"helper-service/proto"

	"google.golang.org/grpc/metadata"
)

type Handler struct {
	proto.UnimplementedHelperServiceServer
}

func (h *Handler) Process(
	ctx context.Context,
	req *proto.Request,
) (*proto.Response, error) {

	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		log.Println("Request ID:", md.Get("x-request-id"))
		log.Println("Correlation ID:", md.Get("x-correlation-id"))
	}

	switch req.MethodName {

	case "CreateUser":
		return createUser(req.Payload)

	case "DeleteUser":
		return deleteUser(req.Payload)

	default:
		return &proto.Response{
			Error: "unknown method",
		}, nil
	}
}
