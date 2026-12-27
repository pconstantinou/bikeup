package logging

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func UnaryInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	if logger == nil {
		logger = slog.Default()
	}
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		logger.Debug("rpc started", "method", info.FullMethod)
		resp, err := handler(ctx, req)
		code := status.Code(err)
		attrs := []any{
			"method", info.FullMethod,
			"code", code.String(),
			"duration_ms", time.Since(start).Milliseconds(),
		}
		healthCheck := info.FullMethod == "/grpc.health.v1.Health/Check" ||
			info.FullMethod == "/grpc.health.v1.Health/Watch"
		switch {
		case healthCheck && code == codes.OK:
			logger.Debug("health check completed", attrs...)
		case code == codes.OK:
			logger.Info("rpc completed", attrs...)
		case code == codes.Internal || code == codes.Unknown || code == codes.Unavailable || code == codes.DataLoss:
			logger.Error("rpc failed", append(attrs, "error", err.Error())...)
		default:
			logger.Info("rpc rejected", attrs...)
		}
		return resp, err
	}
}
