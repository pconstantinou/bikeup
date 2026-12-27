# Architecture decision records

| ADR | Decision |
| --- | --- |
| [0001-grpc-backend.md](0001-grpc-backend.md) | Go gRPC backend as the system of record |
| [0002-jwt-bearer-auth.md](0002-jwt-bearer-auth.md) | BikeUp JWTs in `Authorization: Bearer` |
| [0003-nextjs-bff.md](0003-nextjs-bff.md) | Next.js proxies browser JSON to gRPC |
| [0004-postgres-migrations.md](0004-postgres-migrations.md) | PostgreSQL with up and down migrations |
| [0005-per-user-maintenance-catalog.md](0005-per-user-maintenance-catalog.md) | Recommended maintenance is per user |
| [0006-sqlc-queries.md](0006-sqlc-queries.md) | Application SQL goes through sqlc |
| [0007-ui-distance-units.md](0007-ui-distance-units.md) | UI may show kilometers; backend always uses miles |
