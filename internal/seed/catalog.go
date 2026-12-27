package seed

type Item struct {
	Component      string
	MilesFrequency float64
}

// DefaultCatalog matches the Bike Maintenance spreadsheet Components tab.
func DefaultCatalog() []Item {
	return []Item{
		{Component: "Front tire", MilesFrequency: 4000},
		{Component: "Rear tire", MilesFrequency: 2500},
		{Component: "Front rim", MilesFrequency: 30000},
		{Component: "Rear rim", MilesFrequency: 30000},
		{Component: "Front disk", MilesFrequency: 8000},
		{Component: "Rear disk", MilesFrequency: 8000},
		{Component: "Chain", MilesFrequency: 2000},
		{Component: "Rear cassette", MilesFrequency: 10000},
		{Component: "Front cassette", MilesFrequency: 10000},
		{Component: "Chain wax", MilesFrequency: 400},
		{Component: "Front brake pad", MilesFrequency: 2000},
		{Component: "Rear brake pad", MilesFrequency: 1500},
		{Component: "Bar tape", MilesFrequency: 2000},
	}
}
