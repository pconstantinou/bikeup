# Spreadsheet mapping

This document maps the [Bike Maintenance spreadsheet](https://docs.google.com/spreadsheets/d/10iwAlMQwusCk2-C0lolXZvemoyC2UtLDUn2pcwnkRAc/edit?usp=sharing) to BikeUp APIs and tables.

The sheet has two tabs: `Components` and `Sheet1`. Named ranges: `Table.Components` is `Components!A1:B20`, `Table.Maintenance` is `Sheet1!A:C`, `List.Components` is `Components!A1:A20`.

## Components tab

| Sheet column | Sample | BikeUp |
| --- | --- | --- |
| Components | `Chain wax` | `recommended_maintenance.component` |
| Service Frequency (miles) | `400` | `recommended_maintenance.miles_frequency` |

API:

- `RecommendedMaintenance(component, milesFrequency)` writes a row.
- `ListRecommendedMaintenance()` reads the catalog.

The catalog is per user. Every bike owned by that user uses the same intervals.

### Sample catalog

| Components | Service Frequency (miles) |
| --- | --- |
| Front tire | 4,000 |
| Rear tire | 2,500 |
| Front rim | 30,000 |
| Rear rim | 30,000 |
| Front disk | 8,000 |
| Rear disk | 8,000 |
| Chain | 2,000 |
| Rear cassette | 10,000 |
| Front cassette | 10,000 |
| Chain wax | 400 |
| Front brake pad | 2,000 |
| Rear brake pad | 1,500 |
| Bar tape | 2,000 |

The sheet spells the rear rotor `Rear risk`. BikeUp uses `Rear disk`.

Catalog rows that appear on the Components tab but not yet in the sample log, such as Chain and cassettes, still belong in the user's recommended list. Upcoming maintenance includes them.

## Sheet1 maintenance log

| Sheet column | Sample | BikeUp |
| --- | --- | --- |
| Comp | `Rear tire` | `maintenance_events.component_id` via catalog name |
| Service Mileage | `8000` | `maintenance_events.miles` |
| Next Service | `10500` | Derived: last service miles + frequency. Not stored |

The sheet formula for Next Service is:

```text
VLOOKUP(component, Table.Components, 2, False) + Service Mileage
```

BikeUp uses the same rule on read.

API:

- `PerformMaintenance(bikeId, miles, componentId, optionalDate)` appends a log row.
- `ListMaintenanceHistory(bikeId)` returns the log.

The sample log includes repeated Chain wax rows. History keeps every event. Upcoming uses only the latest event per component.

Some sheet service mileages are formulas, for example `8582.7-30-40-8`. BikeUp stores the resulting miles value. It does not store spreadsheet formulas.

## Current mileage

| Sheet cell | Sample | BikeUp |
| --- | --- | --- |
| Current Milage | `8718.3` | `bikes.current_miles` |

API: `UpdateMileage(bikeId, miles)` and `CreateBike(..., currentMiles)`.

The sheet tracks one bike. BikeUp supports many bikes per user through `ListBikes`, `CreateBike`, and `UpdateBike`.

## Service Due pivot

The sheet builds a pivot of components whose next service is at or behind the current odometer.

| Sheet column | BikeUp field |
| --- | --- |
| Comp | `UpcomingMaintenanceItem.component` |
| Last Service | `last_service_miles` (max service miles for that component) |
| Next Service | `next_service_miles` |
| Amount Overdue | `amount_overdue` |

API: `ListUpcomingMaintenanceForBike(bikeId)`, filter `due = true`.

Amount overdue in the sheet is current miles minus next service miles. BikeUp uses `max(0, current_miles - next_service_miles)`.

## Future Service pivot

| Sheet column | BikeUp field |
| --- | --- |
| Comp | `component` |
| Last Service | `last_service_miles` |
| Next Service | `next_service_miles` |

API: `ListUpcomingMaintenanceForBike(bikeId)`, ordered by `next_service_miles`.

The sheet sorts Future Service by next service. BikeUp uses the same order.

## What the sheet does not have

These BikeUp features have no spreadsheet column:

- Accounts, login, and Google login
- Multiple users
- Multiple bikes, name, and brand
- Optional service date
- Stable component ids

Those fields exist so the spreadsheet model can run as a multi-user application.

## Related documents

- [purpose.md](purpose.md)
- [data-model.md](data-model.md)
- [api.md](api.md)
- [frontend.md](frontend.md)
