# Notes Service - gRPC with Advanced Features

A professional-grade gRPC service demonstrating advanced RPC concepts, efficient binary communication, and inter-service authentication.

## Features

- **gRPC Server**: High-performance binary communication using Protocol Buffers
- **RESTful JSON API**: Automatically generated HTTP gateway using gRPC-Gateway
- **JWT Authentication**: Secure authentication for both gRPC and HTTP endpoints
- **Interceptors**: Comprehensive interceptors for logging, authentication, and recovery
- **Health Checks**: Built-in health check endpoints for service monitoring
- **Graceful Shutdown**: Proper shutdown handling for both gRPC and HTTP servers
- **Docker Support**: Containerized deployment ready

## Technology Stack

- **gRPC/Protobuf**: Efficient binary communication
- **gRPC-Gateway**: Automatic RESTful JSON API generation
- **JWT**: Token-based authentication
- **Interceptors**: Middleware for logging, auth, and error handling
- **Docker**: Containerization and deployment

## Quick Start

### Prerequisites

- Go 1.21+
- Protocol Buffer compiler (protoc)
- gRPC tools

### Installation

1. **Clone and setup the project**
   ```bash
   mkdir -p notes-service
   cd notes-service
   # Create the project structure as shown above
