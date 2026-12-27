# ADR 0006: sqlc for database queries

## Status

Accepted

## Context

The API talks to PostgreSQL for users, bikes, catalogs, and maintenance events. Hand-written `pgx` queries work, but they duplicate scan logic and drift from the schema.

## Decision

All application database reads and writes go through [sqlc](https://sqlc.dev). Query SQL lives in `internal/store/queries`. `sqlc` uses the upgrade migrations as schema and generates typed Go in `internal/store/db`. The store package keeps the existing domain methods and maps generated rows onto those types.

Schema changes still ship as numbered `golang-migrate` files. `sqlc` does not apply migrations.

## Consequences

- Query text is reviewed as SQL, and Go callers get compile-time types.
- A schema or query change requires `sqlc generate`.
- Unique-constraint and not-found mapping stay in the store wrapper.
