package service

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	bikeupv1 "github.com/const/bikeup/gen/go/bikeup/v1"
	"github.com/const/bikeup/internal/auth"
	"github.com/const/bikeup/internal/maintenance"
	"github.com/const/bikeup/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BikeServer struct {
	bikeupv1.UnimplementedBikeServiceServer
	store *store.Store
}

func NewBikeServer(st *store.Store) *BikeServer {
	return &BikeServer{store: st}
}

func (s *BikeServer) CreateBike(ctx context.Context, req *bikeupv1.CreateBikeRequest) (*bikeupv1.Bike, error) {
	userID, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.GetName())
	brand := strings.TrimSpace(req.GetBrand())
	if name == "" || brand == "" {
		return nil, status.Error(codes.InvalidArgument, "name and brand are required")
	}
	if req.GetCurrentMiles() < 0 {
		return nil, status.Error(codes.InvalidArgument, "current_miles must be >= 0")
	}
	bike, err := s.store.CreateBike(ctx, userID, name, brand, maintenance.RoundMiles(req.GetCurrentMiles()))
	if err != nil {
		return nil, status.Error(codes.Internal, "could not create bike")
	}
	return bikeProto(bike), nil
}

func (s *BikeServer) UpdateBike(ctx context.Context, req *bikeupv1.UpdateBikeRequest) (*bikeupv1.Bike, error) {
	userID, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.GetName())
	brand := strings.TrimSpace(req.GetBrand())
	if name == "" || brand == "" {
		return nil, status.Error(codes.InvalidArgument, "name and brand are required")
	}
	bike, err := s.store.UpdateBike(ctx, userID, req.GetBikeId(), name, brand)
	if err != nil {
		return nil, mapStoreErr(err, "could not update bike")
	}
	return bikeProto(bike), nil
}

func (s *BikeServer) UpdateMileage(ctx context.Context, req *bikeupv1.UpdateMileageRequest) (*bikeupv1.Bike, error) {
	userID, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetMiles() < 0 {
		return nil, status.Error(codes.InvalidArgument, "miles must be >= 0")
	}
	bike, err := s.store.UpdateMileage(ctx, userID, req.GetBikeId(), maintenance.RoundMiles(req.GetMiles()))
	if err != nil {
		return nil, mapStoreErr(err, "could not update mileage")
	}
	return bikeProto(bike), nil
}

func (s *BikeServer) ListBikes(ctx context.Context, _ *bikeupv1.ListBikesRequest) (*bikeupv1.ListBikesResponse, error) {
	userID, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	bikes, err := s.store.ListBikes(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "could not list bikes")
	}
	out := make([]*bikeupv1.Bike, 0, len(bikes))
	for i := range bikes {
		out = append(out, bikeProto(&bikes[i]))
	}
	return &bikeupv1.ListBikesResponse{Bikes: out}, nil
}

func (s *BikeServer) PerformMaintenance(ctx context.Context, req *bikeupv1.PerformMaintenanceRequest) (*bikeupv1.MaintenanceEvent, error) {
	userID, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	if req.GetMiles() < 0 {
		return nil, status.Error(codes.InvalidArgument, "miles must be >= 0")
	}
	bike, err := s.store.BikeForOwner(ctx, userID, req.GetBikeId())
	if err != nil {
		return nil, mapStoreErr(err, "could not load bike")
	}
	item, err := s.store.CatalogItemForOwner(ctx, userID, req.GetComponentId())
	if err != nil {
		return nil, mapStoreErr(err, "could not load component")
	}
	performed := time.Now()
	if req.PerformedAt != nil && strings.TrimSpace(req.GetPerformedAt()) != "" {
		performed, err = parseDate(req.GetPerformedAt())
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "performed_at must be YYYY-MM-DD")
		}
	}
	miles := maintenance.RoundMiles(req.GetMiles())
	event, err := s.store.InsertEvent(ctx, bike.ID, item.ID, miles, performed)
	if err != nil {
		return nil, status.Error(codes.Internal, "could not record maintenance")
	}
	if miles > bike.CurrentMiles {
		if _, err := s.store.UpdateMileage(ctx, userID, bike.ID, miles); err != nil {
			return nil, status.Error(codes.Internal, "could not update mileage")
		}
	}
	event.Component = item.Component
	event.MilesFrequency = item.MilesFrequency
	return eventProto(event), nil
}

func (s *BikeServer) ListMaintenanceHistory(ctx context.Context, req *bikeupv1.ListMaintenanceHistoryRequest) (*bikeupv1.ListMaintenanceHistoryResponse, error) {
	userID, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.BikeForOwner(ctx, userID, req.GetBikeId()); err != nil {
		return nil, mapStoreErr(err, "could not load bike")
	}
	events, err := s.store.ListHistory(ctx, req.GetBikeId())
	if err != nil {
		return nil, status.Error(codes.Internal, "could not list history")
	}
	out := make([]*bikeupv1.MaintenanceEvent, 0, len(events))
	for i := range events {
		out = append(out, eventProto(&events[i]))
	}
	return &bikeupv1.ListMaintenanceHistoryResponse{Events: out}, nil
}

func (s *BikeServer) ListUpcomingMaintenanceForBike(ctx context.Context, req *bikeupv1.ListUpcomingMaintenanceForBikeRequest) (*bikeupv1.ListUpcomingMaintenanceForBikeResponse, error) {
	userID, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	bike, err := s.store.BikeForOwner(ctx, userID, req.GetBikeId())
	if err != nil {
		return nil, mapStoreErr(err, "could not load bike")
	}
	catalog, err := s.store.ListCatalog(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "could not list catalog")
	}
	latest, err := s.store.LatestEvents(ctx, bike.ID)
	if err != nil {
		return nil, status.Error(codes.Internal, "could not load history")
	}
	items := make([]maintenance.CatalogItem, 0, len(catalog))
	for _, c := range catalog {
		items = append(items, maintenance.CatalogItem{ID: c.ID, Component: c.Component, MilesFrequency: c.MilesFrequency})
	}
	latestMap := map[string]maintenance.LatestEvent{}
	for id, ev := range latest {
		latestMap[id] = maintenance.LatestEvent{ComponentID: id, Miles: ev.Miles}
	}
	computed := maintenance.ComputeUpcoming(bike.CurrentMiles, items, latestMap)
	sort.Slice(computed, func(i, j int) bool {
		if computed[i].NextServiceMiles == computed[j].NextServiceMiles {
			return computed[i].Component < computed[j].Component
		}
		return computed[i].NextServiceMiles < computed[j].NextServiceMiles
	})
	out := make([]*bikeupv1.UpcomingMaintenanceItem, 0, len(computed))
	for _, item := range computed {
		out = append(out, upcomingProto(item))
	}
	return &bikeupv1.ListUpcomingMaintenanceForBikeResponse{Items: out}, nil
}

func requireUser(ctx context.Context) (string, error) {
	userID, ok := auth.UserID(ctx)
	if !ok {
		return "", status.Error(codes.Unauthenticated, "missing user")
	}
	return userID, nil
}

func mapStoreErr(err error, internalMsg string) error {
	if errors.Is(err, store.ErrNotFound) {
		return status.Error(codes.NotFound, "not found")
	}
	return status.Error(codes.Internal, internalMsg)
}
