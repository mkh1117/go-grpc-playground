# Go gRPC Playground

A practical Go project demonstrating how to build gRPC services using Protocol Buffers, PostgreSQL, and GORM.

The project implements a User Management Service with gRPC, providing a foundation for learning and experimenting with modern service-to-service communication in Go.

## Features

- gRPC server implementation using Go.
- Protocol Buffers for service and message definitions.
- User management operations (CRUD).
- PostgreSQL integration using GORM.
- Automatic database migration.
- Unary Interceptors for request logging.
- Pagination for listing users.
- Docker Compose for PostgreSQL setup.
- Environment-based configuration.

## Tech Stack

| Technology       | Purpose                         |
| ---------------- | ------------------------------- |
| Go               | Backend development             |
| gRPC             | RPC communication               |
| Protocol Buffers | Service and message definitions |
| PostgreSQL       | Relational database             |
| GORM             | ORM and database operations     |
| Docker Compose   | Database environment            |
| Git              | Version control                 |

## Project Structure

```text
go-grpc-playground/
├── gen/
│   └── userpb/
│       ├── user.pb.go
│       └── user_grpc.pb.go
├── internal/
│   ├── database/
│   │   └── postgresql.go
│   └── user/
│       ├── handler.go
|       ├── handler_test.go
│       └── model.go
├── proto/
│   └── user.proto
├── .env.example
├── .gitignore
├── docker-compose.yml
├── go.mod
├── go.sum
├── interceptor.go
└── main.go
```

## Prerequisites

Make sure you have the following installed:

- Go 1.27.1 or compatible version
- Docker
- Docker Compose
- Protocol Buffers Compiler (`protoc`)
- Go Protocol Buffers plugins

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/mkh1117/go-grpc-playground.git
cd go-grpc-playground
```

### 2. Configure environment variables

Create your `.env` file using the example configuration:

```bash
cp .env.example .env
```

Update the database credentials if necessary.

Example:

```env
DB_HOST=localhost
DB_USER=grpc_user
DB_PASSWORD=your_password
DB_NAME=grpc_db
DB_PORT=5433
```

### 3. Start PostgreSQL

```bash
docker compose up -d
```

### 4. Install dependencies

```bash
go mod download
```

### 5. Run the gRPC server

```bash
go run .
```

The server will start on the configured gRPC port.

## Protocol Buffers

The service definition is located in:

```text
proto/user.proto
```

Generated Go files are located in:

```text
gen/userpb/
```

To regenerate the Go code after modifying the `.proto` file:

```bash
protoc --go_out=. --go_opt=module=github.com/mkh1117/go-grpc-playground \
  --go-grpc_out=. --go-grpc_opt=module=github.com/mkh1117/go-grpc-playground \
  proto/user.proto
```

Required plugins:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest

go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

Make sure your Go binary directory is included in your system PATH.

## gRPC Interceptors

The project uses Unary Interceptors to handle cross-cutting concerns such as request logging.

Interceptors provide a middleware-like mechanism for executing shared logic around incoming RPC calls.

## Testing

Run the project tests with:

```bash
go test ./...
```

Check the code:

```bash
go vet ./...
```

## Future Improvements

- Server-side streaming RPCs.
- Authentication and authorization interceptors.
- Unit and integration testing.
- Graceful server shutdown.
- gRPC health checking.
- gRPC reflection and improved debugging support.

## Purpose

This project is part of my backend engineering portfolio, focusing on Go, gRPC, Protocol Buffers, database integration, and service-to-service communication.
