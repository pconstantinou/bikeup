# Database migrations

Schema changes use numbered upgrade and downgrade SQL scripts with [golang-migrate](https://github.com/golang-migrate/migrate). Each version has a pair of files. Upgrade applies the next version. Downgrade reverses it.

Runnable migration files live under `migrations/`.

## Layout

```text
migrations/
  000001_init.up.sql
  000001_init.down.sql
  000002_....up.sql
  000002_....down.sql
```

Rules:

- Versions are zero-padded and increase by one.
- Every `.up.sql` has a matching `.down.sql`.
- Downgrade scripts drop or reverse only what that version introduced.
- Migrations are applied in order. The API applies pending upgrades on start unless `MIGRATE_ON_START=0`.
- Local and deployed environments use the same files.

## Commands

```bash
make migrate-up
make migrate-down
go run ./cmd/migrate up
go run ./cmd/migrate down
```

## Initial upgrade: `000001_init.up.sql`

The first upgrade creates the tables in [data-model.md](data-model.md):

1. Enable `pgcrypto` or use `gen_random_uuid()` from PostgreSQL 13+.
2. Create `users`.
3. Create `bikes` with a foreign key to `users`.
4. Create `recommended_maintenance` with a foreign key to `users` and a unique index on `(owner_id, lower(component))`.
5. Create `maintenance_events` with foreign keys to `bikes` and `recommended_maintenance`.
6. Add the history lookup index on `(bike_id, component_id, miles DESC, performed_at DESC, created_at DESC)`.
7. Add `CHECK` constraints for non-negative miles and positive frequencies.

The committed upgrade SQL is:

```sql
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email text NOT NULL UNIQUE,
  password_hash text,
  google_sub text UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT users_email_lowercase CHECK (email = lower(email)),
  CONSTRAINT users_has_login_method CHECK (
    password_hash IS NOT NULL OR google_sub IS NOT NULL
  )
);

CREATE TABLE bikes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_id uuid NOT NULL REFERENCES users (id),
  name text NOT NULL,
  brand text NOT NULL,
  current_miles numeric(10,1) NOT NULL CHECK (current_miles >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX bikes_owner_id_name_idx ON bikes (owner_id, name);

CREATE TABLE recommended_maintenance (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_id uuid NOT NULL REFERENCES users (id),
  component text NOT NULL,
  miles_frequency numeric(10,1) NOT NULL CHECK (miles_frequency > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX recommended_maintenance_owner_component_uidx
  ON recommended_maintenance (owner_id, lower(component));

CREATE TABLE maintenance_events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  bike_id uuid NOT NULL REFERENCES bikes (id),
  component_id uuid NOT NULL REFERENCES recommended_maintenance (id),
  miles numeric(10,1) NOT NULL CHECK (miles >= 0),
  performed_at date,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX maintenance_events_latest_idx
  ON maintenance_events (bike_id, component_id, miles DESC, performed_at DESC, created_at DESC);
```

## Initial downgrade: `000001_init.down.sql`

```sql
DROP TABLE IF EXISTS maintenance_events;
DROP TABLE IF EXISTS recommended_maintenance;
DROP TABLE IF EXISTS bikes;
DROP TABLE IF EXISTS users;
```

Drop order follows foreign keys: events, catalog, bikes, users.

## Seed data

The spreadsheet catalog is sample data, not schema. `CreateAccount` and first-time Google login seed the new user's catalog with those component names and frequencies. Seed rows live in application code, not in `000001_init`.

Application queries live in `internal/store/queries`. `sqlc` reads the upgrade migrations as schema and generates the Go query layer. After a schema or query change, run `sqlc generate`.

## ERD generation

Generate an ERD from the applied schema with:

```bash
DATABASE_URL=... ./scripts/generate-erd.sh
```

That generated ERD sits in [schema/README.md](schema/README.md), beside the design ERD in [data-model.md](data-model.md).

## Related documents

- [data-model.md](data-model.md)
- [architecture.md](architecture.md)
- [adr/0004-postgres-migrations.md](adr/0004-postgres-migrations.md)
