.PHONY: proto swagger build run-grpc run-rest-gin run-rest-echo run-gateway-gin run-gateway-echo clean help

# INTERVIEW KNOWLEDGE: Why use a Makefile?
# 1. Automation: A Makefile provides a single, uniform interface for common operations (compilation, proto generation, formatting, server boot).
# 2. Reproducibility: It documents exact commands and flags, ensuring that development environment steps are reproducible across the engineering team.

help:
	@echo "Available commands:"
	@echo "  make proto          - Generate Go structs and client/server from product.proto"
	@echo "  make swagger        - Generate Swagger specification JSON/YAML docs for Gin and Echo"
	@echo "  make build          - Compile all services in the repository"
	@echo "  make run-grpc       - Start the standalone backend gRPC server on port 50051"
	@echo "  make run-rest-gin   - Start the Gin REST server on port 8080"
	@echo "  make run-rest-echo  - Start the Echo REST server on port 8081"
	@echo "  make run-gateway-gin  - Start the Gin HTTP -> gRPC Client gateway on port 8082"
	@echo "  make run-gateway-echo - Start the Echo HTTP -> gRPC Client gateway on port 8083"
	@echo "  make clean          - Remove Swagger binaries and tidy the module cache"

proto:
	@echo "Generating Protobuf files..."
	export PATH=$(PATH):$(HOME)/go/bin && protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative grpc/proto/product.proto
	@echo "Protobuf files generated successfully."

swagger:
	@echo "Generating Swagger specifications..."
	./swag init -g rest/gin/main.go -o rest/gin/docs
	./swag init -g rest/echo/main.go -o rest/echo/docs
	@echo "Swagger docs generated successfully."

build: proto swagger
	@echo "Compiling workspace..."
	go build ./...
	@echo "Compilation completed successfully."

run-grpc: proto
	@echo "Starting Standalone backend gRPC server..."
	go run grpc/server/main.go grpc/server/service.go grpc/server/repository.go

run-rest-gin: swagger
	@echo "Starting Gin REST Server..."
	go run rest/gin/main.go rest/gin/handler.go rest/gin/repository.go

run-rest-echo: swagger
	@echo "Starting Echo REST Server..."
	go run rest/echo/main.go rest/echo/handler.go rest/echo/repository.go

run-gateway-gin: proto
	@echo "Starting Gin gRPC HTTP Gateway..."
	go run grpc/client-gin/main.go

run-gateway-echo: proto
	@echo "Starting Echo gRPC HTTP Gateway..."
	go run grpc/client-echo/main.go

clean:
	@echo "Cleaning up Swagger artifacts..."
	rm -rf rest/gin/docs rest/echo/docs
	@echo "Tidying module..."
	go mod tidy
