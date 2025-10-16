package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/hydraserve/services/scheduler/internal/config"
	"github.com/hydraserve/services/scheduler/internal/server"
	"github.com/hydraserve/services/scheduler/pkg/logger"
	"github.com/hydraserve/services/scheduler/pkg/telemetry"
)

func main() {
	// Initialize logger
	log := logger.New(logger.Config{
		Level:  "info",
		Format: "json",
	})

	log.Info().Msg("Starting HydraServe Scheduler...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Initialize telemetry
	tp, err := telemetry.InitTracer(cfg.Telemetry)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize telemetry")
	}
	defer func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			log.Error().Err(err).Msg("Error shutting down tracer provider")
		}
	}()

	// Create server
	srv, err := server.New(cfg, log)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create server")
	}

	// Start gRPC server
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create listener")
	}

	go func() {
		log.Info().Int("port", cfg.GRPCPort).Msg("Starting gRPC server")
		if err := srv.Serve(listener); err != nil {
			log.Fatal().Err(err).Msg("gRPC server error")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down scheduler...")
	srv.Stop()

	log.Info().Msg("Scheduler stopped")
}

