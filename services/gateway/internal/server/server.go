package server

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/cors"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/hydraserve/services/gateway/internal/config"
	"github.com/hydraserve/services/gateway/internal/middleware"
	"github.com/hydraserve/services/gateway/internal/service"
)

// Server represents the gateway server
type Server struct {
	config     *config.Config
	logger     zerolog.Logger
	grpcServer *grpc.Server
	httpRouter *mux.Router
	gatewayService *service.GatewayService
}

// New creates a new gateway server
func New(cfg *config.Config, log zerolog.Logger) (*Server, error) {
	// Create gRPC server with interceptors
	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			middleware.UnaryLoggingInterceptor(log),
			middleware.UnaryAuthInterceptor(cfg.Auth),
		),
		grpc.ChainStreamInterceptor(
			middleware.StreamLoggingInterceptor(log),
			middleware.StreamAuthInterceptor(cfg.Auth),
		),
	)

	// Create gateway service
	gatewayService, err := service.NewGatewayService(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create gateway service: %w", err)
	}

	// Register gRPC service
	// pb.RegisterGatewayServiceServer(grpcServer, gatewayService)

	// Create HTTP router
	httpRouter := mux.NewRouter()

	s := &Server{
		config:         cfg,
		logger:         log,
		grpcServer:     grpcServer,
		httpRouter:     httpRouter,
		gatewayService: gatewayService,
	}

	s.setupHTTPRoutes()

	return s, nil
}

// ServeGRPC starts the gRPC server
func (s *Server) ServeGRPC(listener net.Listener) error {
	return s.grpcServer.Serve(listener)
}

// HTTPHandler returns the HTTP handler
func (s *Server) HTTPHandler() http.Handler {
	// Apply CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	return c.Handler(s.httpRouter)
}

// Stop gracefully stops the server
func (s *Server) Stop() {
	s.grpcServer.GracefulStop()
	s.gatewayService.Close()
}

func (s *Server) setupHTTPRoutes() {
	// Health check
	s.httpRouter.HandleFunc("/health", s.handleHealth).Methods("GET")
	s.httpRouter.HandleFunc("/ready", s.handleReady).Methods("GET")

	// Metrics
	s.httpRouter.Handle("/metrics", promhttp.Handler())

	// API routes with middleware
	api := s.httpRouter.PathPrefix("/v1").Subrouter()
	
	// Apply middleware
	if s.config.Auth.Enabled {
		api.Use(middleware.HTTPAuthMiddleware(s.config.Auth))
	}
	if s.config.RateLimit.Enabled {
		api.Use(middleware.RateLimitMiddleware(s.config.RateLimit))
	}
	api.Use(middleware.LoggingMiddleware(s.logger))
	api.Use(middleware.TracingMiddleware())

	// Inference endpoints
	api.HandleFunc("/completions", s.handleCompletion).Methods("POST")
	api.HandleFunc("/chat/completions", s.handleChatCompletion).Methods("POST")
	api.HandleFunc("/models", s.handleListModels).Methods("GET")
	api.HandleFunc("/models/{model}", s.handleGetModel).Methods("GET")

	// gRPC-Gateway (REST to gRPC bridge)
	s.setupGRPCGateway(api)
}

func (s *Server) setupGRPCGateway(router *mux.Router) {
	ctx := context.Background()
	gwmux := runtime.NewServeMux()

	// Connect to our own gRPC server
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	endpoint := fmt.Sprintf("localhost:%d", s.config.GRPCPort)
	
	// Register gRPC-Gateway handlers
	// pb.RegisterGatewayServiceHandlerFromEndpoint(ctx, gwmux, endpoint, opts)
	
	_ = ctx
	_ = gwmux
	_ = endpoint
	_ = opts

	// Mount gRPC-Gateway
	// router.PathPrefix("/").Handler(gwmux)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy"}`))
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	// Check if scheduler is reachable
	if err := s.gatewayService.HealthCheck(r.Context()); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"status":"not ready","error":"scheduler unavailable"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ready"}`))
}

func (s *Server) handleCompletion(w http.ResponseWriter, r *http.Request) {
	s.gatewayService.HandleCompletion(w, r)
}

func (s *Server) handleChatCompletion(w http.ResponseWriter, r *http.Request) {
	s.gatewayService.HandleChatCompletion(w, r)
}

func (s *Server) handleListModels(w http.ResponseWriter, r *http.Request) {
	s.gatewayService.HandleListModels(w, r)
}

func (s *Server) handleGetModel(w http.ResponseWriter, r *http.Request) {
	s.gatewayService.HandleGetModel(w, r)
}

