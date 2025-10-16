package server

import (
	"context"
	"net"

	"github.com/go-redis/redis/v8"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"

	"github.com/hydraserve/services/kvcache/internal/cache"
	"github.com/hydraserve/services/kvcache/internal/config"
)

type Server struct {
	config     *config.Config
	logger     zerolog.Logger
	grpcServer *grpc.Server
	cache      *cache.Cache
}

func New(cfg *config.Config, log zerolog.Logger) (*Server, error) {
	// Connect to Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddress,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	// Test connection
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}

	c := cache.New(rdb, cfg, log)

	grpcServer := grpc.NewServer()

	s := &Server{
		config:     cfg,
		logger:     log,
		grpcServer: grpcServer,
		cache:      c,
	}

	return s, nil
}

func (s *Server) Serve(listener net.Listener) error {
	return s.grpcServer.Serve(listener)
}

func (s *Server) Stop(ctx context.Context) {
	s.grpcServer.GracefulStop()
	s.cache.Close()
}

