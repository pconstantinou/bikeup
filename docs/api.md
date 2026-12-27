# API

BikeUp exposes gRPC services. The Next.js BFF maps browser JSON onto these RPCs. Field names below are the product contract. Proto files use the same names in `snake_case`. A generated HTML reference lives in [api-html/index.html](api-html/index.html).

Authenticated RPCs require `authorization: Bearer <jwt>` metadata. The user id comes from the token.

Request messages carry [Protovalidate](https://protovalidate.com/) rules for email format, string length, allowed characters, UUID identifiers, mileage ranges, and calendar dates. The gRPC API enforces those rules and returns `INVALID_ARGUMENT` when a request fails validation.

| Input | Rules |
| --- | --- |
| Email | Valid email, at most 254 characters |
| Create-account password | 8 to 72 characters, no control characters |
| Login password | 1 to 72 characters |
| Google `id_token` | Google JWT, or local `dev:<email>` token, at most 8192 characters |
| Bike name and brand | 1 to 80 characters; letters, numbers, spaces, and `. , ' & ( ) / + -` |
| Catalog component | 1 to 60 characters; letters, numbers, spaces, and `' - /` |
| Miles | Finite number from 0 to 999999999. Always miles, even when the UI shows kilometers |
| Catalog frequency | Finite number from 0.1 to 999999999. Always miles |
| Bike and component ids | UUID |
| `performed_at` | Optional `YYYY-MM-DD` |

## Services

| Service | RPCs |
| --- | --- |
| `AuthService` | `CreateAccount`, `Login`, `LoginWithGoogle`, `GetAccount` |
| `BikeService` | `CreateBike`, `UpdateBike`, `UpdateMileage`, `ListBikes`, `PerformMaintenance`, `ListMaintenanceHistory`, `ListUpcomingMaintenanceForBike` |
| `MaintenanceService` | `RecommendedMaintenance`, `ListRecommendedMaintenance` |

## Common types

### User

| Field | Type | Notes |
| --- | --- | --- |
| `id` | string (UUID) | |
| `email` | string | |
| `created_at` | string | Account creation time in RFC3339 |

### AuthSession

| Field | Type | Notes |
| --- | --- | --- |
| `token` | string | BikeUp JWT |
| `user` | User | |

### Bike

| Field | Type | Notes |
| --- | --- | --- |
| `id` | string (UUID) | |
| `name` | string | |
| `brand` | string | |
| `current_miles` | decimal | Miles, one decimal place allowed |

### RecommendedMaintenanceItem

| Field | Type | Notes |
| --- | --- | --- |
| `id` | string (UUID) | Component id used by `PerformMaintenance` |
| `component` | string | Display name, for example `Chain wax` |
| `miles_frequency` | decimal | Interval in miles |

### MaintenanceEvent

| Field | Type | Notes |
| --- | --- | --- |
| `id` | string (UUID) | |
| `bike_id` | string (UUID) | |
| `component_id` | string (UUID) | |
| `component` | string | Name at read time |
| `miles` | decimal | Odometer when the work was done |
| `performed_at` | date, optional | Calendar date of the work |
| `next_service_miles` | decimal | `miles + miles_frequency` at read time |

### UpcomingMaintenanceItem

| Field | Type | Notes |
| --- | --- | --- |
| `component_id` | string (UUID) | |
| `component` | string | |
| `miles_frequency` | decimal | |
| `last_service_miles` | decimal, optional | Empty if the component has never been serviced on this bike |
| `next_service_miles` | decimal | See calculation rules |
| `current_miles` | decimal | Bike odometer |
| `miles_remaining` | decimal | `next_service_miles - current_miles`. Negative when overdue |
| `amount_overdue` | decimal | `max(0, current_miles - next_service_miles)` |
| `due` | bool | `current_miles >= next_service_miles` |

## AuthService

### CreateAccount

Public.

Request: `email`, `password`  
Response: `AuthSession`

Errors: `INVALID_ARGUMENT`, `ALREADY_EXISTS`

### Login

Public.

Request: `email`, `password`  
Response: `AuthSession`

Errors: `INVALID_ARGUMENT`, `UNAUTHENTICATED`

### LoginWithGoogle

Public.

Request: `id_token` (Google ID token)  
Response: `AuthSession`

Errors: `INVALID_ARGUMENT`, `UNAUTHENTICATED`

### GetAccount

Authenticated.

Request: empty  
Response: `User`

Returns the caller's `id`, `email`, and `created_at`. The user id comes from the bearer token.

Errors: `UNAUTHENTICATED`, `NOT_FOUND`

## BikeService

### CreateBike

Authenticated.

Request: `name`, `brand`, `current_miles`  
Response: `Bike`

Creates a bike owned by the caller. `current_miles` must be `>= 0`.

Errors: `UNAUTHENTICATED`, `INVALID_ARGUMENT`

### UpdateBike

Authenticated.

Request: `bike_id`, `name`, `brand`  
Response: `Bike`

Changes the bike name and brand/model. The bike must belong to the caller. Mileage is unchanged.

Errors: `UNAUTHENTICATED`, `INVALID_ARGUMENT`, `NOT_FOUND`

### UpdateMileage

Authenticated. Original request name: `UpdateMiliage`.

Request: `bike_id`, `miles`  
Response: `Bike`

Sets the bike odometer. `miles` must be `>= 0`. The first implementation allows a lower value so a rider can correct a mistaken entry. History rows are not rewritten.

Errors: `UNAUTHENTICATED`, `INVALID_ARGUMENT`, `NOT_FOUND`

### ListBikes

Authenticated.

Request: empty  
Response: repeated `Bike`

Returns bikes owned by the caller, ordered by name.

Errors: `UNAUTHENTICATED`

### PerformMaintenance

Authenticated.

Request: `bike_id`, `miles`, `component_id`, `performed_at` optional  
Response: `MaintenanceEvent`

Records that the catalog component was serviced on the bike at `miles`. If `performed_at` is omitted, the server stores the current date. `component_id` must belong to the caller's catalog. `bike_id` must belong to the caller.

If `miles` is greater than the bike's `current_miles`, the server also updates the bike odometer to `miles`. That matches the spreadsheet habit of logging service at the current reading.

Errors: `UNAUTHENTICATED`, `INVALID_ARGUMENT`, `NOT_FOUND`

### ListMaintenanceHistory

Authenticated.

Request: `bike_id`  
Response: repeated `MaintenanceEvent`

Returns every event for the bike, newest service mileage first, then newest `performed_at`. This is the spreadsheet maintenance log.

Errors: `UNAUTHENTICATED`, `NOT_FOUND`

### ListUpcomingMaintenanceForBike

Authenticated.

Request: `bike_id`  
Response: repeated `UpcomingMaintenanceItem`

Returns one row per catalog component for the caller. Rows are ordered by `next_service_miles` ascending, which matches the spreadsheet Future Service view. Due items are those with `due = true`. Amount overdue matches the spreadsheet Service Due view.

If a catalog component has no event on this bike, `last_service_miles` is empty and `next_service_miles` equals `miles_frequency`. Calculation rules are in [data-model.md](data-model.md).

Errors: `UNAUTHENTICATED`, `NOT_FOUND`

## MaintenanceService

### RecommendedMaintenance

Authenticated.

Request: `component`, `miles_frequency`  
Response: `RecommendedMaintenanceItem`

Upserts the caller's catalog row for that component name. `miles_frequency` must be `> 0`. Component names are unique per user, case-insensitive.

Errors: `UNAUTHENTICATED`, `INVALID_ARGUMENT`

### ListRecommendedMaintenance

Authenticated. Original request name: `ListRecommendedMaintainence`.

Request: empty  
Response: repeated `RecommendedMaintenanceItem`

Returns the caller's catalog ordered by component name.

Errors: `UNAUTHENTICATED`

## BFF routes

The browser uses JSON. Suggested routes:

| Browser route | RPC |
| --- | --- |
| `POST /api/accounts` | `CreateAccount` |
| `POST /api/login` | `Login` |
| `POST /api/login/google` | `LoginWithGoogle` |
| `GET /api/account` | `GetAccount` |
| `GET /api/bikes` | `ListBikes` |
| `POST /api/bikes` | `CreateBike` |
| `PATCH /api/bikes/{bikeId}` | `UpdateBike` |
| `PATCH /api/bikes/{bikeId}/mileage` | `UpdateMileage` |
| `POST /api/bikes/{bikeId}/maintenance` | `PerformMaintenance` |
| `GET /api/bikes/{bikeId}/maintenance` | `ListMaintenanceHistory` |
| `GET /api/bikes/{bikeId}/upcoming` | `ListUpcomingMaintenanceForBike` |
| `PUT /api/recommended-maintenance` | `RecommendedMaintenance` |
| `GET /api/recommended-maintenance` | `ListRecommendedMaintenance` |

The browser JSON contract uses miles. If the UI is set to kilometers, React converts to miles before calling these routes. The BFF does not convert units.

The BFF forwards the bearer token and maps gRPC status codes to HTTP:

| gRPC | HTTP |
| --- | --- |
| `OK` | 200 |
| `INVALID_ARGUMENT` | 400 |
| `UNAUTHENTICATED` | 401 |
| `NOT_FOUND` | 404 |
| `ALREADY_EXISTS` | 409 |
| `INTERNAL` | 500 |

## Status and spelling

The original request used `UpdateMiliage`, `ListRecommendedMaintainence`, and `CrerateBike`. The API uses the corrected names `UpdateMileage`, `ListRecommendedMaintenance`, and `CreateBike`. Behavior matches the original list.

## Related documents

- [auth.md](auth.md)
- [data-model.md](data-model.md)
- [spreadsheet-mapping.md](spreadsheet-mapping.md)
- [frontend.md](frontend.md)
