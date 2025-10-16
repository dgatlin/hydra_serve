package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/hydraserve/services/kvcache/internal/config"
	"github.com/hydraserve/services/kvcache/internal/server"
	"github.com/hydraserve/services/kvcache/pkg/logger"
)

func main() {
	log := logger.New(logger.Config{
		Level:  "info",
		Format: "json",
	})

	log.Info().Msg("Starting HydraServe KV-Cache Service...")

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	srv, err := server.New(cfg, log)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create server")
	}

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

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down KV-cache service...")
	srv.Stop(context.Background())
	log.Info().Msg("KV-cache service stopped")
}

