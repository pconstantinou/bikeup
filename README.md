# BikeUp

BikeUp is a bike maintenance tracker. Riders create an account, register bikes, log mileage, record component service, and see what is due next.

The product model comes from the [Bike Maintenance spreadsheet](https://docs.google.com/spreadsheets/d/10iwAlMQwusCk2-C0lolXZvemoyC2UtLDUn2pcwnkRAc/edit?usp=sharing). Each rider keeps a catalog of components and mileage intervals. Each bike has a current odometer and a history of service events. Upcoming work is derived from the latest service mileage plus the catalog interval, compared with the bike's current miles.

## Stack

| Layer | Choice |
| --- | --- |
| API | Go gRPC services |
| Identity | Bearer JWT on authenticated RPCs |
| Persistence | PostgreSQL |
| Schema changes | Numbered upgrade and downgrade SQL migrations |
| Web UI | Responsive React / Next.js app with a Strava-like look |
| Browser access | Next.js BFF that proxies JSON requests to gRPC |

## Documentation

| Document | Contents |
| --- | --- |
| [docs/purpose.md](docs/purpose.md) | Audience, spreadsheet workflows, scope |
| [docs/architecture.md](docs/architecture.md) | System context, containers, components, request flow |
| [docs/auth.md](docs/auth.md) | Account creation, login, Google login, JWT |
| [docs/api.md](docs/api.md) | gRPC services and RPC contracts |
| [docs/api-html/index.html](docs/api-html/index.html) | Generated readable API reference |
| [docs/data-model.md](docs/data-model.md) | Entities, constraints, ERD, upcoming calculations |
| [docs/schema/README.md](docs/schema/README.md) | ERD generated from the live schema |
| [docs/migrations.md](docs/migrations.md) | Upgrade and downgrade migration layout |
| [docs/frontend.md](docs/frontend.md) | Screens, responsive layout, BFF |
| [docs/ecs.md](docs/ecs.md) | AWS ECS Fargate deployment, logging, and configuration |
| [docs/spreadsheet-mapping.md](docs/spreadsheet-mapping.md) | Sheet columns mapped to APIs and tables |
| [docs/walkthrough/README.md](docs/walkthrough/README.md) | Sample run screenshots |
| [docs/adr/](docs/adr/) | Architecture decision records |

## Local development

Requirements: Go 1.26+, Node 22+, Docker, `buf`, `sqlc`.

```bash
docker compose up -d postgres
export DATABASE_URL='postgres://bikeup:bikeup@127.0.0.1:5433/bikeup?sslmode=disable'
export JWT_SECRET='local-dev-secret-change-me'
export GOOGLE_DEV_MODE=1

make migrate-up
make generate     # protobuf and sqlc
make api          # terminal 1, gRPC :9090
cd web && npm install && npm run dev   # terminal 2, http://localhost:3000
```

Application SQL lives in `internal/store/queries`. `sqlc` generates the Go query layer in `internal/store/db`.

Or run the full stack:

```bash
docker compose up --build
```

Local Google login uses `GOOGLE_DEV_MODE=1`. The login page accepts a Google email and the API treats `dev:<email>` as a verified Google identity. Set `GOOGLE_CLIENT_ID` to verify real Google ID tokens.

Logging uses `LOG_LEVEL=debug|info|error`. The API writes `slog` records and defaults to JSON. Local `make api` uses text output. The web BFF writes `pino` JSON. See [docs/ecs.md](docs/ecs.md) for ECS task, service, secret, and CloudWatch configuration.

## Tests

```bash
docker compose up -d postgres
make test
```

Unit tests cover JWT, passwords, Google dev verification, and upcoming-maintenance math. Integration tests exercise the gRPC API against Postgres.

## API docs, ERD, walkthrough

```bash
./scripts/generate-api-docs.sh
DATABASE_URL=... ./scripts/generate-erd.sh
cd web && npx playwright install chromium && npm run walkthrough
```

## CI

GitHub Actions:

- runs Go and web tests
- generates readable API documentation as a workflow artifact
- builds the API and web Docker images
