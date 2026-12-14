package main

import (
    "context"
    "log"
    "time"

    "google.golang.org/grpc"
    "google.golang.org/grpc/status"
)

func LoggingUnaryInterceptor() grpc.UnaryServerInterceptor {
    return func(ctx context.Context,req any,info *grpc.UnaryServerInfo,handler grpc.UnaryHandler) (any, error) {

        start := time.Now()

       
        resp, err := handler(ctx, req)

        duration := time.Since(start)

        code := status.Code(err)

        log.Printf(
            "gRPC Method: %s | Status: %s | Duration: %s",
            info.FullMethod,
            code,
            duration,
        )

        return resp, err
    }
}