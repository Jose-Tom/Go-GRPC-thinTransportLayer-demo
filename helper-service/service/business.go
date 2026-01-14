package service

import "helper-service/proto"

func createUser(payload []byte) (*proto.Response, error) {
	return &proto.Response{
		Payload: []byte(`{"status":"user created"}`),
	}, nil
}

func deleteUser(payload []byte) (*proto.Response, error) {
	return &proto.Response{
		Payload: []byte(`{"status":"user deleted"}`),
	}, nil
}
