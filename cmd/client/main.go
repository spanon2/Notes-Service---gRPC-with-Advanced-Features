package main

import (
	"context"
	"log"

	"github.com/your-username/notes-service/gen/notes"
	"github.com/your-username/notes-service/internal/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Create authenticator (same secret as server)
	authenticator := auth.NewAuthenticator("your-secret-key-change-in-production")

	// Generate token
	token, err := authenticator.GenerateToken("test-user")
	if err != nil {
		log.Fatalf("Failed to generate token: %v", err)
	}

	// Create gRPC connection with auth interceptor
	conn, err := grpc.Dial("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(authInterceptor(token)),
	)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := notes.NewNotesServiceClient(conn)

	// Test creating a note
	ctx := context.Background()
	createResp, err := client.CreateNote(ctx, &notes.CreateNoteRequest{
		Title:   "Test Note",
		Content: "This is a test note content",
	})
	if err != nil {
		log.Fatalf("Failed to create note: %v", err)
	}
	log.Printf("Created note: %+v", createResp)

	// Test getting the note
	getResp, err := client.GetNote(ctx, &notes.GetNoteRequest{
		Id: createResp.Id,
	})
	if err != nil {
		log.Fatalf("Failed to get note: %v", err)
	}
	log.Printf("Got note: %+v", getResp)

	// Test listing notes
	listResp, err := client.ListNotes(ctx, &notes.ListNotesRequest{})
	if err != nil {
		log.Fatalf("Failed to list notes: %v", err)
	}
	log.Printf("List notes: %+v", listResp)
}

func authInterceptor(token string) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
