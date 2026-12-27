package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	bikeupv1 "github.com/const/bikeup/gen/go/bikeup/v1"
	"github.com/const/bikeup/internal/auth"
	"github.com/const/bikeup/internal/config"
	"github.com/const/bikeup/internal/logging"
	"github.com/const/bikeup/internal/migrate"
	"github.com/const/bikeup/internal/rpcvalidate"
	"github.com/const/bikeup/internal/service"
	"github.com/const/bikeup/internal/store"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	logger, err := logging.Setup(logging.Options{
		Level:   cfg.LogLevel,
		Format:  cfg.LogFormat,
		Service: cfg.ServiceName,
	})
	if err != nil {
		slog.Error("invalid logging configuration", "error", err)
		os.Exit(1)
	}

	logger.Info("starting bikeup api",
		"grpc_addr", cfg.GRPCAddr,
		"migrate_on_start", cfg.MigrateOnStart,
		"google_dev_mode", cfg.GoogleDevMode,
		"log_level", cfg.LogLevel,
		"log_format", cfg.LogFormat,
	)
	logger.Debug("configuration loaded",
		"migrations_path", cfg.MigrationsPath,
		"jwt_ttl", cfg.JWTTTL.String(),
		"google_client_id_set", cfg.GoogleClientID != "",
	)

	if cfg.MigrateOnStart {
		logger.Info("applying database migrations", "path", cfg.MigrationsPath)
		if err := migrate.Up(cfg.DatabaseURL, cfg.MigrationsPath); err != nil {
			logger.Error("migrate failed", "error", err)
			os.Exit(1)
		}
		logger.Debug("database migrations applied")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	st, err := store.Connect(ctx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		logger.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer st.Close()
	logger.Info("database connection ready")

	tokens := auth.NewTokenService(cfg.JWTSecret, cfg.JWTTTL)
	google := auth.NewGoogleVerifier(cfg.GoogleClientID, cfg.GoogleDevMode)
	validator, err := rpcvalidate.NewValidator()
	if err != nil {
		logger.Error("protovalidate setup failed", "error", err)
		os.Exit(1)
	}

	server := grpc.NewServer(grpc.ChainUnaryInterceptor(
		logging.UnaryInterceptor(logger),
		auth.UnaryInterceptor(tokens),
		rpcvalidate.UnaryInterceptor(validator),
	))
	bikeupv1.RegisterAuthServiceServer(server, service.NewAuthServer(st, tokens, google))
	bikeupv1.RegisterBikeServiceServer(server, service.NewBikeServer(st))
	bikeupv1.RegisterMaintenanceServiceServer(server, service.NewMaintenanceServer(st))

	hs := health.NewServer()
	healthpb.RegisterHealthServer(server, hs)
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	reflection.Register(server)

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		logger.Error("listen failed", "addr", cfg.GRPCAddr, "error", err)
		os.Exit(1)
	}

	go func() {
		logger.Info("bikeup api listening", "addr", cfg.GRPCAddr)
		if err := server.Serve(lis); err != nil {
			logger.Error("grpc serve failed", "error", err)
			os.Exit(1)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	received := <-sig
	logger.Info("shutting down", "signal", received.String())
	server.GracefulStop()
	logger.Info("shutdown complete")
}
