package service

import (
	"context"
	"strings"

	bikeupv1 "github.com/const/bikeup/gen/go/bikeup/v1"
	"github.com/const/bikeup/internal/maintenance"
	"github.com/const/bikeup/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type MaintenanceServer struct {
	bikeupv1.UnimplementedMaintenanceServiceServer
	store *store.Store
}

func NewMaintenanceServer(st *store.Store) *MaintenanceServer {
	return &MaintenanceServer{store: st}
}

func (s *MaintenanceServer) RecommendedMaintenance(ctx context.Context, req *bikeupv1.RecommendedMaintenanceRequest) (*bikeupv1.RecommendedMaintenanceItem, error) {
	userID, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	component := strings.TrimSpace(req.GetComponent())
	if component == "" {
		return nil, status.Error(codes.InvalidArgument, "component is required")
	}
	if req.GetMilesFrequency() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "miles_frequency must be > 0")
	}
	item, err := s.store.UpsertCatalogItem(ctx, userID, component, maintenance.RoundMiles(req.GetMilesFrequency()))
	if err != nil {
		return nil, status.Error(codes.Internal, "could not save recommended maintenance")
	}
	return catalogProto(item), nil
}

func (s *MaintenanceServer) ListRecommendedMaintenance(ctx context.Context, _ *bikeupv1.ListRecommendedMaintenanceRequest) (*bikeupv1.ListRecommendedMaintenanceResponse, error) {
	userID, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	items, err := s.store.ListCatalog(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "could not list recommended maintenance")
	}
	out := make([]*bikeupv1.RecommendedMaintenanceItem, 0, len(items))
	for i := range items {
		out = append(out, catalogProto(&items[i]))
	}
	return &bikeupv1.ListRecommendedMaintenanceResponse{Items: out}, nil
}
