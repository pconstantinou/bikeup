# Architecture

BikeUp is a Go gRPC backend, a PostgreSQL database, and a React web UI. Browsers talk to a Next.js server. That server proxies requests to the gRPC API. The API is the system of record.

## System context

```mermaid
flowchart LR
  Rider[Rider]
  BikeUp[BikeUp]
  Google[GoogleIdentity]

  Rider -->|uses in browser or phone| BikeUp
  BikeUp -->|verifies Google ID token| Google
```

The rider is the only human actor. Google is an external identity provider used only for Login with Google.

## Containers

```mermaid
flowchart LR
  Browser[ReactWeb]
  BFF[NextJsBFF]
  API[GoGrpcApi]
  PG[(Postgres)]
  Google[GoogleOAuth]

  Browser -->|HTTPS JSON plus Bearer JWT| BFF
  BFF -->|gRPC plus Bearer JWT| API
  API --> PG
  API -->|token verification| Google
```

| Container | Responsibility |
| --- | --- |
| React web | Screens for auth, bikes, mileage, history, catalog, and upcoming work. Responsive layout. |
| Next.js BFF | Serves the UI. Accepts browser JSON. Forwards the bearer token. Calls gRPC. Returns JSON. |
| Go gRPC API | Public auth RPCs and authenticated bike and maintenance RPCs. Validates JWTs. Enforces ownership. |
| PostgreSQL | Users, bikes, recommended maintenance, maintenance events. |
| Google Identity | Issues ID tokens that BikeUp verifies during Login with Google. |

Browsers do not call gRPC directly. Native gRPC needs HTTP/2 framing that browser JavaScript does not expose cleanly. The BFF keeps the public browser contract as HTTPS JSON and keeps the backend contract as gRPC.

## Components inside the Go API

```mermaid
flowchart TB
  Interceptor[AuthInterceptor]
  AuthSvc[AuthService]
  BikeSvc[BikeService]
  MaintSvc[MaintenanceService]
  Users[(users)]
  Bikes[(bikes)]
  Catalog[(recommended_maintenance)]
  Events[(maintenance_events)]

  Interceptor --> AuthSvc
  Interceptor --> BikeSvc
  Interceptor --> MaintSvc
  AuthSvc --> Users
  BikeSvc --> Bikes
  BikeSvc --> Catalog
  BikeSvc --> Events
  MaintSvc --> Catalog
  MaintSvc --> Events
  MaintSvc --> Bikes
```

| Component | Responsibility |
| --- | --- |
| Auth interceptor | Reads `authorization` metadata. Allows public RPCs without a token. Rejects authenticated RPCs with a missing or invalid token. Puts the user id in request context. |
| Auth service | `CreateAccount`, `Login`, `LoginWithGoogle`, `GetAccount`. Issues BikeUp JWTs and returns the caller's profile. |
| Bike service | `CreateBike`, `UpdateBike`, `UpdateMileage`, `ListBikes`, `PerformMaintenance`, `ListMaintenanceHistory`, `ListUpcomingMaintenanceForBike`. Checks that the bike belongs to the caller. |
| Maintenance service | `RecommendedMaintenance`, `ListRecommendedMaintenance`. Reads and writes the caller's catalog. |
| Persistence | `sqlc`-generated queries against PostgreSQL. Migrations own schema changes. |

Service boundaries follow the API list. Upcoming maintenance is a bike read because it needs the bike odometer, the bike's history, and the owner's catalog.

## Request flow

### Public login

```mermaid
sequenceDiagram
  participant UI as ReactWeb
  participant BFF as NextJsBFF
  participant API as GoGrpcApi
  participant DB as Postgres

  UI->>BFF: POST /api/login JSON
  BFF->>API: Login RPC
  API->>DB: lookup user by email
  DB-->>API: user row
  API-->>BFF: JWT and user profile
  BFF-->>UI: JWT and user profile
  UI->>UI: store bearer token
```

### Authenticated bike read

```mermaid
sequenceDiagram
  participant UI as ReactWeb
  participant BFF as NextJsBFF
  participant API as GoGrpcApi
  participant DB as Postgres

  UI->>BFF: GET /api/bikes Authorization Bearer JWT
  BFF->>API: ListBikes with authorization metadata
  API->>API: validate JWT and load user id
  API->>DB: select bikes where owner_id = user id
  DB-->>API: bike rows
  API-->>BFF: bike list
  BFF-->>UI: JSON bike list
```

The BFF does not interpret authorization beyond forwarding the bearer token. The Go interceptor is the authority for identity.

## Identity

Authenticated RPCs take the user from the bearer token. Request bodies do not carry a user id. See [auth.md](auth.md).

## Data and derived views

PostgreSQL stores source records only:

- users
- bikes
- recommended_maintenance
- maintenance_events

Upcoming, due, and overdue values are computed when `ListUpcomingMaintenanceForBike` runs. See [data-model.md](data-model.md).

Schema changes ship as numbered upgrade and downgrade SQL files. See [migrations.md](migrations.md).

## Repository layout

The implementation uses this layout:

```text
bikeup/
  README.md
  docs/
  proto/
    bikeup/v1/
      auth.proto
      bike.proto
      maintenance.proto
    buf/validate/validate.proto
    grpc/health/v1/health.proto
  cmd/
    api/                 # gRPC server
    migrate/             # upgrade and downgrade runner
  internal/
    auth/
    config/
    logging/
    maintenance/
    migrate/
    seed/
    service/
    store/
      queries/           # sqlc query SQL
      db/                # sqlc-generated Go
  migrations/
    000001_init.up.sql
    000001_init.down.sql
  sqlc.yaml
  web/                   # Next.js + React
  scripts/
    generate-erd.sh
    generate-api-docs.sh
  Dockerfile.api
  Dockerfile.web
  docker-compose.yml
  deploy/ecs/
  .github/workflows/ci.yml
```

## Cross-cutting rules

- TLS terminates in front of the BFF in deployed environments. Local development may use HTTP.
- The gRPC API listens on an internal port. The browser origin talks only to the BFF.
- Passwords are stored as hashes. JWTs are signed with a server secret or key pair that is not committed.
- Every bike and history query is scoped by the authenticated user id.
- Distances use a decimal miles type so values such as `8718.3` survive round-trip. The API, BFF, and database always use miles. The React UI may display kilometers and convert them to miles before each request.
- API errors use gRPC status codes. The BFF maps them to HTTP status codes for the UI.
- The API logs with `slog` and the BFF logs with `pino`. Both honor `LOG_LEVEL=debug|info|error` and write JSON suitable for CloudWatch on ECS. See [ecs.md](ecs.md).

## Related documents

- [purpose.md](purpose.md)
- [auth.md](auth.md)
- [api.md](api.md)
- [data-model.md](data-model.md)
- [frontend.md](frontend.md)
- [ecs.md](ecs.md)
- [adr/](adr/)
