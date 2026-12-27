package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestUnaryInterceptorLogsSuccessAtInfo(t *testing.T) {
	var buf bytes.Buffer
	logger, err := Setup(Options{Level: "info", Format: "json", Service: "bikeup-api", Output: &buf})
	if err != nil {
		t.Fatal(err)
	}
	interceptor := UnaryInterceptor(logger)
	_, err = interceptor(context.Background(), "secret-password", &grpc.UnaryServerInfo{
		FullMethod: "/bikeup.v1.AuthService/Login",
	}, func(context.Context, any) (any, error) {
		return "ok", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	line := buf.String()
	if !strings.Contains(line, `"msg":"rpc completed"`) {
		t.Fatalf("missing completion log: %s", line)
	}
	if strings.Contains(line, "secret-password") {
		t.Fatalf("request payload leaked into logs: %s", line)
	}
}

func TestUnaryInterceptorLogsInternalAtError(t *testing.T) {
	var buf bytes.Buffer
	logger, err := Setup(Options{Level: "info", Format: "json", Output: &buf})
	if err != nil {
		t.Fatal(err)
	}
	interceptor := UnaryInterceptor(logger)
	_, err = interceptor(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: "/bikeup.v1.BikeService/ListBikes",
	}, func(context.Context, any) (any, error) {
		return nil, status.Error(codes.Internal, "database down")
	})
	if status.Code(err) != codes.Internal {
		t.Fatalf("got %v", err)
	}
	var row map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &row); err != nil {
		t.Fatal(err)
	}
	if row["level"] != "ERROR" {
		t.Fatalf("expected ERROR, got %v in %s", row["level"], buf.String())
	}
}

func TestUnaryInterceptorKeepsHealthChecksAtDebug(t *testing.T) {
	var buf bytes.Buffer
	logger, err := Setup(Options{Level: "info", Format: "json", Output: &buf})
	if err != nil {
		t.Fatal(err)
	}
	interceptor := UnaryInterceptor(logger)
	_, err = interceptor(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: "/grpc.health.v1.Health/Check",
	}, func(context.Context, any) (any, error) {
		return "ok", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if buf.Len() != 0 {
		t.Fatalf("health check should stay quiet at info: %s", buf.String())
	}
}
