package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/your-username/notes-service/internal/auth"
	grpcserver "github.com/your-username/notes-service/internal/server/grpc"
	httpserver "github.com/your-username/notes-service/internal/server/http"
)

func main() {
	authenticator := auth.NewAuthenticator("your-secret-key-change-in-production")

	grpcServer, err := grpcserver.NewGRPCServer(50051, authenticator)
	if err != nil {
		log.Fatalf("Failed to create gRPC server: %v", err)
	}

	go func() {
		if err := grpcServer.Start(); err != nil {
			log.Fatalf("Failed to start gRPC server: %v", err)
		}
	}()

	httpServer := httpserver.NewHTTPServer(8080, "localhost:50051", authenticator)

	go func() {
		if err := httpServer.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down servers...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	httpServer.Stop(ctx)
	grpcServer.Stop()

	log.Println("Servers stopped")
}
