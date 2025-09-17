package grpcserver

import (
	"fmt"
	"log"
	"net"

	"github.com/your-username/notes-service/internal/auth"
	"github.com/your-username/notes-service/internal/interceptor"
	"github.com/your-username/notes-service/internal/service"
	"github.com/your-username/notes-service/internal/storage"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

type GRPCServer struct {
	server   *grpc.Server
	listener net.Listener
}

func NewGRPCServer(port int, authenticator *auth.Authenticator) (*GRPCServer, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, fmt.Errorf("failed to listen: %v", err)
	}

	// Create interceptors
	authInterceptor := interceptor.NewAuthInterceptor(authenticator)

	// Create gRPC server with interceptors
	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.RecoveryUnaryInterceptor(),
			interceptor.LoggingUnaryInterceptor(),
			authInterceptor.Unary(),
		),
		grpc.ChainStreamInterceptor(
			interceptor.RecoveryStreamInterceptor(),
			interceptor.LoggingStreamInterceptor(),
			authInterceptor.Stream(),
		),
	)

	// Register services
	storage := storage.NewMemoryStorage()
	notesService := service.NewNotesService(storage)
	notes.RegisterNotesServiceServer(server, notesService)

	// Register health check
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(server, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	// Enable reflection for testing
	reflection.Register(server)

	return &GRPCServer{
		server:   server,
		listener: listener,
	}, nil
}

func (s *GRPCServer) Start() error {
	log.Printf("Starting gRPC server on %s", s.listener.Addr().String())
	return s.server.Serve(s.listener)
}

func (s *GRPCServer) Stop() {
	log.Println("Stopping gRPC server...")
	s.server.GracefulStop()
	log.Println("gRPC server stopped")
}

func (s *GRPCServer) GetListener() net.Listener {
	return s.listener
}
