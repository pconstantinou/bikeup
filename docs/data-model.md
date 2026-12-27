# Data model

PostgreSQL stores source records. Upcoming, due, and overdue values are computed from those records. All stored distances are miles. A kilometer display setting in the UI does not change the schema.

## ERD

```mermaid
erDiagram
  users ||--o{ bikes : owns
  users ||--o{ recommended_maintenance : catalogs
  bikes ||--o{ maintenance_events : logs
  recommended_maintenance ||--o{ maintenance_events : serviced_as

  users {
    uuid id PK
    text email UK
    text password_hash
    text google_sub UK
    timestamptz created_at
    timestamptz updated_at
  }

  bikes {
    uuid id PK
    uuid owner_id FK
    text name
    text brand
    numeric current_miles
    timestamptz created_at
    timestamptz updated_at
  }

  recommended_maintenance {
    uuid id PK
    uuid owner_id FK
    text component
    numeric miles_frequency
    timestamptz created_at
    timestamptz updated_at
  }

  maintenance_events {
    uuid id PK
    uuid bike_id FK
    uuid component_id FK
    numeric miles
    date performed_at
    timestamptz created_at
  }
```

The live schema ERD is generated into [schema/README.md](schema/README.md) by `scripts/generate-erd.sh`. This mermaid ERD remains the design source.

## Tables

### users

| Column | Type | Constraints |
| --- | --- | --- |
| `id` | `uuid` | Primary key |
| `email` | `text` | Not null, unique, stored lowercase |
| `password_hash` | `text` | Nullable for Google-only accounts |
| `google_sub` | `text` | Nullable, unique when present |
| `created_at` | `timestamptz` | Not null |
| `updated_at` | `timestamptz` | Not null |

A user must have `password_hash`, `google_sub`, or both.

### bikes

| Column | Type | Constraints |
| --- | --- | --- |
| `id` | `uuid` | Primary key |
| `owner_id` | `uuid` | Not null, references `users(id)` |
| `name` | `text` | Not null |
| `brand` | `text` | Not null. Brand or model shown in the UI |
| `current_miles` | `numeric(10,1)` | Not null, `>= 0` |
| `created_at` | `timestamptz` | Not null |
| `updated_at` | `timestamptz` | Not null |

Index: `(owner_id, name)`.

### recommended_maintenance

This is the per-user catalog. It corresponds to the spreadsheet Components tab.

| Column | Type | Constraints |
| --- | --- | --- |
| `id` | `uuid` | Primary key |
| `owner_id` | `uuid` | Not null, references `users(id)` |
| `component` | `text` | Not null |
| `miles_frequency` | `numeric(10,1)` | Not null, `> 0` |
| `created_at` | `timestamptz` | Not null |
| `updated_at` | `timestamptz` | Not null |

Unique: `(owner_id, lower(component))`.

The catalog applies to every bike owned by that user. There is no per-bike frequency override in the first product.

### maintenance_events

This is the per-bike service log. It corresponds to the spreadsheet maintenance rows.

| Column | Type | Constraints |
| --- | --- | --- |
| `id` | `uuid` | Primary key |
| `bike_id` | `uuid` | Not null, references `bikes(id)` |
| `component_id` | `uuid` | Not null, references `recommended_maintenance(id)` |
| `miles` | `numeric(10,1)` | Not null, `>= 0` |
| `performed_at` | `date` | Nullable. API fills today's date when omitted |
| `created_at` | `timestamptz` | Not null |

Index: `(bike_id, component_id, miles DESC, performed_at DESC, created_at DESC)`.

`component_id` must belong to the same user who owns the bike. The API enforces that. A check can also be added with a trigger or a composite ownership query at write time.

Deleting a catalog component is out of scope for the first API. If it is added later, history rows must keep a component name snapshot or the delete must be blocked while events exist.

## Upcoming and overdue calculation

For a given bike and each catalog component owned by the bike's owner:

1. Find the latest event for that bike and component. Latest means greatest `miles`, then greatest `performed_at`, then greatest `created_at`.
2. If an event exists:
   - `last_service_miles = event.miles`
   - `next_service_miles = event.miles + miles_frequency`
3. If no event exists:
   - `last_service_miles` is empty
   - `next_service_miles = miles_frequency`
   - This treats a new bike as starting from 0 miles for never-serviced components. A rider who creates a bike at 8,718 miles should log current component state, as the spreadsheet does with rows such as front rim at 0 and rear tire at 8,000.
4. `due = bike.current_miles >= next_service_miles`
5. `amount_overdue = max(0, bike.current_miles - next_service_miles)`
6. `miles_remaining = next_service_miles - bike.current_miles`

Spreadsheet example at current mileage `8718.3`:

| Component | Last service | Frequency | Next service | Due | Amount overdue |
| --- | --- | --- | --- | --- | --- |
| Bar tape | 6,504.7 | 2,000 | 8,504.7 | yes | 213.6 |
| Chain wax | 8,718.3 | 400 | 9,118.3 | no | 0 |
| Rear tire | 8,000 | 2,500 | 10,500 | no | 0 |
| Front disk | 8,504.7 | 8,000 | 16,504.7 | no | 0 |

The sheet's Service Due pivot showed Bar tape overdue by 2,000 and Chain wax overdue by 400 against an earlier snapshot of the log. BikeUp uses the same arithmetic against the latest event and the current odometer.

## Why upcoming work is not stored

The spreadsheet computes next service with `VLOOKUP` plus last service miles. Storing next service would drift when the catalog frequency changes or when a newer event is logged. BikeUp stores events and frequencies, then derives the rest on read.

## Related documents

- [migrations.md](migrations.md)
- [api.md](api.md)
- [spreadsheet-mapping.md](spreadsheet-mapping.md)
