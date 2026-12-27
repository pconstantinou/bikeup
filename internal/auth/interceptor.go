package auth

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var publicMethods = map[string]struct{}{
	"/bikeup.v1.AuthService/CreateAccount":   {},
	"/bikeup.v1.AuthService/Login":           {},
	"/bikeup.v1.AuthService/LoginWithGoogle": {},
	"/grpc.health.v1.Health/Check":           {},
	"/grpc.health.v1.Health/Watch":           {},
	"/grpc.reflection.v1.ServerReflection/ServerReflectionInfo":      {},
	"/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo": {},
}

func UnaryInterceptor(tokens *TokenService) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if _, ok := publicMethods[info.FullMethod]; ok {
			return handler(ctx, req)
		}
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing authorization")
		}
		values := md.Get("authorization")
		if len(values) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization")
		}
		raw := values[0]
		if !strings.HasPrefix(strings.ToLower(raw), "bearer ") {
			return nil, status.Error(codes.Unauthenticated, "authorization must be a bearer token")
		}
		claims, err := tokens.Parse(strings.TrimSpace(raw[7:]))
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}
		ctx = WithUser(ctx, claims.Subject, claims.Email)
		return handler(ctx, req)
	}
}
