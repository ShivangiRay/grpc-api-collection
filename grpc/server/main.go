package main

import (
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	proto "github.com/ShivangiRay/grpc-api-collection/grpc/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// INTERVIEW KNOWLEDGE: Why is TCP listening structured this way?
// 1. Transport Layer: gRPC runs on top of HTTP/2, which itself runs on TCP.
//    We use `net.Listen("tcp", ":50051")` to bind to port 50051 and start listening for TCP connections.
// 2. Multi-plexing: gRPC uses a single TCP connection to stream multiple requests/responses simultaneously.
// 3. Reflection: We call `reflection.Register(s)`. This allows clients (like `grpcurl` or Postman) to query
//    the server at runtime to discover the service definitions (methods, request/response structures).
//    It is standard practice to enable reflection in development/staging environments, but disable it in production.
func main() {
	// 1. Create a TCP listener on port 50051
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen on port 50051: %v", err)
	}

	// 2. Initialize repository and service implementation
	repo := NewRepository()
	service := NewProductServiceServer(repo)

	// 3. Initialize the gRPC server instance
	// We can pass options to `grpc.NewServer()`, such as interceptors (middlewares), connection timeouts,
	// and message size limits.
	grpcServer := grpc.NewServer()

	// 4. Register our service implementation with the gRPC server
	proto.RegisterProductServiceServer(grpcServer, service)

	// 5. Register gRPC Reflection
	reflection.Register(grpcServer)

	// 6. Handle Graceful Shutdown
	// In production, we don't want to kill connections abruptly.
	// We setup a channel to catch OS signals (SIGINT/SIGTERM).
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Println("gRPC Server starting on :50051...")
		log.Println("gRPC Reflection enabled (grpcurl can be used).")
		if err := grpcServer.Serve(listener); err != nil {
			log.Fatalf("failed to serve gRPC requests: %v", err)
		}
	}()

	// Block here until a signal is received
	sig := <-sigChan
	log.Printf("Received signal %v. Initiating graceful shutdown...", sig)

	// GracefulStop stops the gRPC server gracefully. It:
	// - Stops accepting new connections/RPCs.
	// - Blocks until all active RPCs have completed.
	// - Closes active TCP connections.
	grpcServer.GracefulStop()
	log.Println("gRPC Server shutdown completed successfully.")
}
