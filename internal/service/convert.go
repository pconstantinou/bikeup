package service

import (
	"time"

	bikeupv1 "github.com/const/bikeup/gen/go/bikeup/v1"
	"github.com/const/bikeup/internal/maintenance"
	"github.com/const/bikeup/internal/store"
)

func bikeProto(b *store.Bike) *bikeupv1.Bike {
	return &bikeupv1.Bike{
		Id:           b.ID,
		Name:         b.Name,
		Brand:        b.Brand,
		CurrentMiles: b.CurrentMiles,
	}
}

func catalogProto(item *store.CatalogItem) *bikeupv1.RecommendedMaintenanceItem {
	return &bikeupv1.RecommendedMaintenanceItem{
		Id:             item.ID,
		Component:      item.Component,
		MilesFrequency: item.MilesFrequency,
	}
}

func eventProto(e *store.Event) *bikeupv1.MaintenanceEvent {
	out := &bikeupv1.MaintenanceEvent{
		Id:               e.ID,
		BikeId:           e.BikeID,
		ComponentId:      e.ComponentID,
		Component:        e.Component,
		Miles:            e.Miles,
		NextServiceMiles: maintenance.RoundMiles(e.Miles + e.MilesFrequency),
	}
	if e.PerformedAt != nil {
		d := e.PerformedAt.Format("2006-01-02")
		out.PerformedAt = &d
	}
	return out
}

func upcomingProto(item maintenance.UpcomingItem) *bikeupv1.UpcomingMaintenanceItem {
	out := &bikeupv1.UpcomingMaintenanceItem{
		ComponentId:      item.ComponentID,
		Component:        item.Component,
		MilesFrequency:   item.MilesFrequency,
		NextServiceMiles: item.NextServiceMiles,
		CurrentMiles:     item.CurrentMiles,
		MilesRemaining:   item.MilesRemaining,
		AmountOverdue:    item.AmountOverdue,
		Due:              item.Due,
	}
	if item.LastServiceMiles != nil {
		v := *item.LastServiceMiles
		out.LastServiceMiles = &v
	}
	return out
}

func parseDate(value string) (time.Time, error) {
	return time.Parse("2006-01-02", value)
}
