package main

import (
	"log"
	"net"

	"github.com/mkh1117/go-grpc-playground/gen/userpb"
	"github.com/mkh1117/go-grpc-playground/internal/database"
	"github.com/mkh1117/go-grpc-playground/internal/user"
	"google.golang.org/grpc"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	err = db.AutoMigrate(&user.User{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	userHandler := user.NewHandler(db)

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(LoggingUnaryInterceptor()),)

	userpb.RegisterUserServiceServer(
    grpcServer,
    userHandler,
	)

	lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        log.Fatal("Failed to listen:", err)
    }

    log.Println("Database connected successfully!")
    log.Println("Users table migrated successfully!")
    log.Println("gRPC server is running on :50051")

    if err := grpcServer.Serve(lis); err != nil {
        log.Fatal("Failed to serve:", err)
    }
}
