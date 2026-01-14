# Go gRPC Thin Transport Demo

This project demonstrates two Go microservices communicating via gRPC,
using protobuf as a thin transport layer.

## Services

### helper-service
- gRPC server
- Implements business logic
- Receives request & correlation IDs via gRPC metadata

### api-gateway
- gRPC client
- Sends request & correlation IDs
- Acts as the entry point

## How to run

### 1. Start helper-service
```bash
cd helper-service
go run .
