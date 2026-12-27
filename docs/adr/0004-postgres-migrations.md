# ADR 0004: PostgreSQL with upgrade and downgrade migrations

## Status

Accepted

## Context

BikeUp must persist accounts, bikes, catalogs, and maintenance history. The product request asks for PostgreSQL, an ERD in the repository, and upgrade and downgrade database scripts.

## Decision

PostgreSQL is the database. Schema changes ship as numbered `golang-migrate` files: `NNNNNN_name.up.sql` and `NNNNNN_name.down.sql`. After implementation, an ERD is generated from the applied schema and committed, in addition to the design ERD in `docs/data-model.md`.

## Consequences

- Every schema change is reversible through the matching down script.
- Local and deployed environments share the same migration files.
- Derived upcoming and overdue values are not stored, so migrations do not include those columns.
