package maintenance

import "testing"

func TestComputeUpcomingSpreadsheetExample(t *testing.T) {
	catalog := []CatalogItem{
		{ID: "bar", Component: "Bar tape", MilesFrequency: 2000},
		{ID: "wax", Component: "Chain wax", MilesFrequency: 400},
		{ID: "rear", Component: "Rear tire", MilesFrequency: 2500},
		{ID: "disk", Component: "Front disk", MilesFrequency: 8000},
	}
	latest := map[string]LatestEvent{
		"bar":  {ComponentID: "bar", Miles: 6504.7},
		"wax":  {ComponentID: "wax", Miles: 8718.3},
		"rear": {ComponentID: "rear", Miles: 8000},
		"disk": {ComponentID: "disk", Miles: 8504.7},
	}

	items := ComputeUpcoming(8718.3, catalog, latest)
	got := map[string]UpcomingItem{}
	for _, item := range items {
		got[item.Component] = item
	}

	bar := got["Bar tape"]
	if !bar.Due || bar.NextServiceMiles != 8504.7 || bar.AmountOverdue != 213.6 {
		t.Fatalf("bar tape: %+v", bar)
	}
	wax := got["Chain wax"]
	if wax.Due || wax.NextServiceMiles != 9118.3 || wax.AmountOverdue != 0 {
		t.Fatalf("chain wax: %+v", wax)
	}
	rear := got["Rear tire"]
	if rear.Due || rear.NextServiceMiles != 10500 {
		t.Fatalf("rear tire: %+v", rear)
	}
}

func TestComputeUpcomingNeverServiced(t *testing.T) {
	items := ComputeUpcoming(100, []CatalogItem{
		{ID: "chain", Component: "Chain", MilesFrequency: 2000},
	}, nil)
	if len(items) != 1 {
		t.Fatalf("expected 1 item")
	}
	if items[0].LastServiceMiles != nil {
		t.Fatalf("expected empty last service")
	}
	if items[0].NextServiceMiles != 2000 || items[0].Due {
		t.Fatalf("unexpected upcoming: %+v", items[0])
	}
}

func TestRoundMiles(t *testing.T) {
	if RoundMiles(8718.34) != 8718.3 {
		t.Fatalf("got %v", RoundMiles(8718.34))
	}
}
