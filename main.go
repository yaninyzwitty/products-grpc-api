package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/e2b-dev/infra/packages/shared/pkg/telemetry"
	"github.com/google/uuid"
	"github.com/yaninyzwitty/products-grpc-api/controllers"
	database "github.com/yaninyzwitty/products-grpc-api/db"
	"github.com/yaninyzwitty/products-grpc-api/env"
	productsv1 "github.com/yaninyzwitty/products-grpc-api/gen/products/v1"
	"github.com/yaninyzwitty/products-grpc-api/pkg"
	"google.golang.org/grpc"
)

const (
	serviceName    = "products-grpc-api"
	serviceVersion = "1.0.0"

	defaultPort = 80
)

var (
	commitSHA                  string
	expectedMigrationTimestamp string
	cfg                        = &pkg.Config{}
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// --- Parse CLI flags ---
	var (
		port  int
		debug string
	)
	flag.IntVar(&port, "port", defaultPort, "Port for gRPC server")
	flag.StringVar(&debug, "debug", "false", "Enable debug mode")
	flag.Parse()

	// --- Load configuration ---
	if err := cfg.LoadConfig("config.yaml"); err != nil {
		slog.Error("Failed to load configuration", "error", err)
		return 1
	}

	// --- Initialize telemetry ---
	serviceInstanceID := uuid.New().String()
	nodeID := env.GetNodeID()

	var tel *telemetry.Client
	if telemetry.OtelCollectorGRPCEndpoint == "" {
		tel = telemetry.NewNoopClient()
	} else {
		var err error
		tel, err = telemetry.New(ctx, nodeID, serviceName, commitSHA, serviceVersion, serviceInstanceID)
		if err != nil {
			slog.Error("Failed to initialize telemetry", "error", err)
			return 1
		}
	}
	defer func() {
		if err := tel.Shutdown(ctx); err != nil {
			slog.Error("Telemetry shutdown error", "error", err)
		}
	}()

	slog.Info("Starting gRPC service...",
		"service", serviceName,
		"version", serviceVersion,
		"node_id", nodeID,
		"port", port,
	)

	// --- Database connection ---
	db, err := database.Connect(cfg.PostgresConnectionString)
	if err != nil {
		slog.Error("Database connection failed", "error", err)
		return 1
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("Error closing database connection", "error", err)
		}
	}()

	// --- Initialize gRPC server ---
	server := grpc.NewServer()
	productService := controllers.NewProductsController()

	productsv1.RegisterProductServiceServer(server, productService)

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		slog.Error("Failed to start TCP listener", "error", err)
		return 1
	}

	// --- Handle graceful shutdown ---
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		slog.Info("gRPC server is now listening", "port", port)
		if err := server.Serve(listener); err != nil {
			slog.Error("gRPC server error", "error", err)
			cancel()
		}
	}()

	// Wait for termination signal
	<-stop

	slog.Info("Shutdown signal received. Stopping gRPC server...")
	server.GracefulStop()
	slog.Info("Server stopped gracefully")

	return 0
}
