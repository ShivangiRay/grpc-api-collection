# REST & gRPC API Collection (Gin, Echo, and gRPC)

An educational, interview-oriented Go repository showcasing **CRUD APIs (GET, POST, PATCH, DELETE)** implemented in:
1. **Gin REST API Server** (Port `:8080` with Swagger UI)
2. **Echo REST API Server** (Port `:8081` with Swagger UI)
3. **Standalone gRPC backend server** (Port `:50051` with reflection enabled)
4. **Gin HTTP -> gRPC Client Gateway** (Port `:8082` parsing REST JSON and invoking gRPC backend)
5. **Echo HTTP -> gRPC Client Gateway** (Port `:8083` parsing REST JSON and invoking gRPC backend)

---

## Repository Structure

```text
grpc-api-collection/
├── go.mod                     # Go module definition and dependencies
├── Makefile                   # Automation for building, running, and generating proto/swagger docs
├── tools.go                   # Tracks build-time tool dependencies (e.g., swag CLI)
├── models/                    # Shared data models and DTOs
│   └── product.go             # Product structs with validation tags and documentation
│
├── rest/                      # REST API Implementations
│   ├── gin/                   # Standalone Gin REST API
│   │   ├── main.go            # Entry point for Gin REST server
│   │   ├── handler.go         # HTTP route handlers with Swagger annotations
│   │   ├── repository.go      # Thread-safe in-memory product repository
│   │   └── docs/              # Generated Swagger UI spec files
│   └── echo/                  # Standalone Echo REST API
│       ├── main.go            # Entry point for Echo REST server
│       ├── handler.go         # HTTP route handlers with Swagger annotations
│       ├── repository.go      # Thread-safe in-memory product repository
│       └── docs/              # Generated Swagger UI spec files
│
└── grpc/                      # gRPC Service Implementations
    ├── proto/                 # Protobuf definitions and generated code
    │   ├── product.proto      # Schema file (contract)
    │   ├── product.pb.go      # Generated message serialization structs
    │   └── product_grpc.pb.go # Generated gRPC client/server interfaces
    │
    ├── server/                # Backend gRPC Server
    │   ├── main.go            # Starts TCP listener, registers service, handles OS signals
    │   ├── service.go         # Implements the generated gRPC Service Server interface
    │   └── repository.go      # Thread-safe backend in-memory repository
    │
    ├── client-gin/            # Gin REST Gateway connecting as a gRPC Client
    │   └── main.go            # Persists gRPC ClientConn, maps REST routes, translates status errors
    │
    └── client-echo/           # Echo REST Gateway connecting as a gRPC Client
        └── main.go            # Persists gRPC ClientConn, maps REST routes, translates status errors
```

---

## Detailed Interview Knowledge Guide

### 1. Choice of Libraries (REST vs gRPC)
- **Gin vs Echo**:
  - **Gin** uses a custom radix tree router (modified from `HttpRouter`) that allocates zero garbage variables during route matching. This makes it highly performant. It is the most popular Go web framework.
  - **Echo** is a lightweight, clean, and extensible framework. Echo separates context bindings and validations cleanly (implementing `echo.Context` interface), which makes it significantly easier to mock and unit test than Gin.
- **gRPC** is chosen for backend inter-service communication because it uses **HTTP/2** (enabling header compression, multiplexing multiple requests over a single TCP connection, and bi-directional streaming) and **Protocol Buffers** (a compact binary serialization format that is up to 5-10x faster and smaller than JSON).

### 2. Why `int64` and not `int`?
- **Platform Independence**: In Go, `int` is platform-dependent: 32 bits on 32-bit systems, and 64 bits on 64-bit systems. If you serialize an `int` on a 64-bit server and send it over the wire to a 32-bit system or a database client, it can trigger buffer overflows or truncation errors.
- **Database Safety**: IDs in database tables frequently exceed 2.1 billion (the maximum limit of a signed 32-bit integer). Using `int64` allows sequence IDs to scale up to 9.2 quintillion safely.
- **Protobuf Alignment**: Protocol buffers require explicit sizes (like `int32` or `int64`). Using `int64` in Go maps cleanly without casting.

### 3. Pointer Receivers vs Value Receivers
- **Safety (Mutexes)**: Structs managing concurrent state (like repositories) contain mutexes (`sync.RWMutex`). If you use a value receiver `(r Repository) Method()`, Go copies the struct (and its mutex) by value. Copying a locked mutex is a severe race condition and bug. Pointer receivers `(r *Repository)` pass the struct by reference, keeping the mutex locked state consistent.
- **Mutability**: Pointer receivers allow a method to modify the actual struct fields (e.g. inserting into a map or incrementing sequences). Value receivers modify a local copy, and changes are discarded upon function exit.
- **Performance**: Passing a pointer (8 bytes) avoids copying large struct memory payloads on every function invocation.

### 4. Concurrency Safety in Go Servers
- Go's HTTP and gRPC servers allocate a **new goroutine** to handle each incoming request concurrently. 
- Go maps are **not thread-safe**. If two goroutines attempt to write to (or read and write to) a map concurrently, the Go runtime crashes immediately with a fatal map concurrent write error.
- To make memory stores thread-safe, we use `sync.RWMutex`:
  - `RLock()` / `RUnlock()`: Allows multiple goroutines to read the map concurrently.
  - `Lock()` / `Unlock()`: Blocks all reads and writes while a single goroutine modifies the map.

### 5. Swagger Documentation Setup
- We use the `swaggo/swag` tool to generate Swagger 2.0 specifications.
- Swagger tags are declared as comments above handlers (e.g. `@Summary`, `@Param`, `@Success`, `@Router`).
- The Swagger CLI parses these comments, compiles them into a JSON specification, and generates Go files in a `docs/` package.
- By importing the generated `docs` package blank (`import _ "path/to/docs"`), its `init()` function runs at boot time and registers the API spec with our middleware, making Swagger UI interactive at `/swagger/index.html`.

---

## How to Run the Applications

### Prerequisites
Make sure you have Go installed (v1.24+ or v1.25+ recommended).

### 1. Generating Protobuf and Swagger Files
To generate proto code and Swagger specifications, run:
```bash
make proto
make swagger
```

### 2. Standalone REST Servers
- **Start Gin REST Server** (Port `8080`):
  ```bash
  make run-rest-gin
  ```
  Visit the Swagger UI at: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

- **Start Echo REST Server** (Port `8081`):
  ```bash
  make run-rest-echo
  ```
  Visit the Swagger UI at: [http://localhost:8081/swagger/index.html](http://localhost:8081/swagger/index.html)

### 3. Backend gRPC Server & Clients
- **Start Backend gRPC Server** (Port `50051`):
  ```bash
  make run-grpc
  ```
- **Start Gin gRPC Client Gateway** (Port `8082`):
  ```bash
  make run-gateway-gin
  ```
- **Start Echo gRPC Client Gateway** (Port `8083`):
  ```bash
  make run-gateway-echo
  ```

---

## CRUD API Testing Examples (cURL)

You can query any of the active ports (`8080`, `8081`, `8082`, `8083`) using the following curl scripts:

### 1. Create a Product (POST)
```bash
curl -X POST http://localhost:8080/api/v1/products \
     -H "Content-Type: application/json" \
     -d '{"name": "Mechanical Keyboard", "description": "RGB backlight brown switches", "price": 89.99}'
```

### 2. List All Products (GET)
```bash
curl -X GET http://localhost:8080/api/v1/products
```

### 3. Get Single Product (GET)
```bash
curl -X GET http://localhost:8080/api/v1/products/1
```

### 4. Update Product (PATCH)
```bash
curl -X PATCH http://localhost:8080/api/v1/products/1 \
     -H "Content-Type: application/json" \
     -d '{"price": 79.99}'
```

### 5. Delete Product (DELETE)
```bash
curl -X DELETE http://localhost:8080/api/v1/products/1
```
*(To test the gRPC gateway endpoints, simply swap port `8080` with `8082` or `8083` and append `/grpc` in the URL: `http://localhost:8082/api/v1/grpc/products`)*
