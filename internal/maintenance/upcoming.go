package maintenance

import "math"

type CatalogItem struct {
	ID             string
	Component      string
	MilesFrequency float64
}

type LatestEvent struct {
	ComponentID string
	Miles       float64
}

type UpcomingItem struct {
	ComponentID      string
	Component        string
	MilesFrequency   float64
	LastServiceMiles *float64
	NextServiceMiles float64
	CurrentMiles     float64
	MilesRemaining   float64
	AmountOverdue    float64
	Due              bool
}

func RoundMiles(v float64) float64 {
	return math.Round(v*10) / 10
}

func ComputeUpcoming(currentMiles float64, catalog []CatalogItem, latest map[string]LatestEvent) []UpcomingItem {
	currentMiles = RoundMiles(currentMiles)
	items := make([]UpcomingItem, 0, len(catalog))
	for _, c := range catalog {
		freq := RoundMiles(c.MilesFrequency)
		item := UpcomingItem{
			ComponentID:    c.ID,
			Component:      c.Component,
			MilesFrequency: freq,
			CurrentMiles:   currentMiles,
		}
		if ev, ok := latest[c.ID]; ok {
			last := RoundMiles(ev.Miles)
			item.LastServiceMiles = &last
			item.NextServiceMiles = RoundMiles(last + freq)
		} else {
			item.NextServiceMiles = freq
		}
		item.MilesRemaining = RoundMiles(item.NextServiceMiles - currentMiles)
		overdue := currentMiles - item.NextServiceMiles
		if overdue < 0 {
			overdue = 0
		}
		item.AmountOverdue = RoundMiles(overdue)
		item.Due = currentMiles >= item.NextServiceMiles
		items = append(items, item)
	}
	return items
}
