package server

import (
	"context"
	"net"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"net/http"

	"github.com/hydraserve/services/scheduler/internal/allocator"
	"github.com/hydraserve/services/scheduler/internal/batcher"
	"github.com/hydraserve/services/scheduler/internal/config"
	"github.com/hydraserve/services/scheduler/internal/registry"
)

// Server represents the scheduler server
type Server struct {
	config     *config.Config
	logger     zerolog.Logger
	grpcServer *grpc.Server
	registry   *registry.Registry
	allocator  *allocator.Allocator
	batcher    *batcher.Batcher
	// pb.UnimplementedSchedulerServiceServer
}

// New creates a new scheduler server
func New(cfg *config.Config, log zerolog.Logger) (*Server, error) {
	// Create gRPC server
	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			loggingInterceptor(log),
		),
	)

	// Create registry
	reg := registry.New()

	// Create allocator
	strategy := allocator.Strategy(cfg.Scheduling.Strategy)
	alloc := allocator.New(reg, strategy, cfg.Scheduling.PreferCachedModel)

	// Create batcher
	batch := batcher.New(cfg.Batching)

	s := &Server{
		config:     cfg,
		logger:     log,
		grpcServer: grpcServer,
		registry:   reg,
		allocator:  alloc,
		batcher:    batch,
	}

	// Register gRPC service
	// pb.RegisterSchedulerServiceServer(grpcServer, s)

	// Start background workers
	go s.healthCheckWorker()
	go s.metricsServer()

	return s, nil
}

// Serve starts the gRPC server
func (s *Server) Serve(listener net.Listener) error {
	return s.grpcServer.Serve(listener)
}

// Stop gracefully stops the server
func (s *Server) Stop() {
	s.batcher.Close()
	s.grpcServer.GracefulStop()
}

// ScheduleInference selects a node for an inference request
func (s *Server) ScheduleInference(ctx context.Context, modelID string, sessionID string) (*registry.Node, error) {
	req := allocator.Request{
		RequestID: "req-" + time.Now().Format("20060102150405"),
		ModelID:   modelID,
		SessionID: sessionID,
		ResourcesNeeded: allocator.Resources{
			GPUCount:    1,
			GPUMemoryMB: 8192,
		},
	}

	result, err := s.allocator.Allocate(req)
	if err != nil {
		s.logger.Error().Err(err).Str("model", modelID).Msg("Failed to allocate node")
		return nil, status.Error(codes.ResourceExhausted, "no available nodes")
	}

	s.logger.Info().
		Str("node_id", result.Node.ID).
		Str("model", modelID).
		Int64("estimated_wait_ms", result.EstimatedWaitMS).
		Msg("Scheduled inference request")

	return result.Node, nil
}

// RegisterNode registers an inference node
func (s *Server) RegisterNode(ctx context.Context, node *registry.Node) error {
	if err := s.registry.Register(node); err != nil {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	s.logger.Info().
		Str("node_id", node.ID).
		Str("address", node.Address).
		Int("gpus", node.Resources.TotalGPUs).
		Msg("Registered node")

	return nil
}

// UnregisterNode removes a node
func (s *Server) UnregisterNode(ctx context.Context, nodeID string) error {
	if err := s.registry.Unregister(nodeID); err != nil {
		return status.Error(codes.NotFound, err.Error())
	}

	s.logger.Info().Str("node_id", nodeID).Msg("Unregistered node")
	return nil
}

// UpdateNodeStatus updates node resource status
func (s *Server) UpdateNodeStatus(ctx context.Context, nodeID string, status registry.NodeStatus, resources registry.Resources) error {
	if err := s.registry.UpdateStatus(nodeID, status, resources); err != nil {
		return err
	}

	return nil
}

func (s *Server) healthCheckWorker() {
	ticker := time.NewTicker(s.config.Scheduling.NodeHealthCheckPeriod)
	defer ticker.Stop()

	for range ticker.C {
		removed := s.registry.CleanupStaleNodes(s.config.Scheduling.NodeTimeout)
		if removed > 0 {
			s.logger.Warn().Int("count", removed).Msg("Removed stale nodes")
		}
	}
}

func (s *Server) metricsServer() {
	if s.config.Telemetry.MetricsPort == 0 {
		return
	}

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	addr := ":2112"
	s.logger.Info().Str("addr", addr).Msg("Starting metrics server")

	if err := http.ListenAndServe(addr, mux); err != nil {
		s.logger.Error().Err(err).Msg("Metrics server error")
	}
}

func loggingInterceptor(logger zerolog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)

		logger.Info().
			Str("method", info.FullMethod).
			Dur("duration_ms", time.Since(start)).
			Err(err).
			Msg("gRPC call")

		return resp, err
	}
}

