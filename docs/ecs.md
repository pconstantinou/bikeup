# AWS ECS deployment

BikeUp runs on Amazon ECS with AWS Fargate. The public entry point is the Next.js web service behind an Application Load Balancer. The Go gRPC API stays private. PostgreSQL runs on Amazon RDS. Containers write JSON logs to stdout so CloudWatch Logs can index `debug`, `info`, and `error` events.

Replace the account, region, subnet, security group, image, and secret placeholders in `deploy/ecs/` before you register task definitions.

## Topology

```mermaid
flowchart LR
  Rider[RiderBrowser]
  ALB[ApplicationLoadBalancer]
  Web[EcsWebService]
  API[EcsApiService]
  RDS[(RdsPostgres)]
  CW[CloudWatchLogs]
  SM[SecretsManager]

  Rider -->|HTTPS| ALB
  ALB -->|HTTP :3000| Web
  Web -->|gRPC api.bikeup.local:9090| API
  API --> RDS
  API --> SM
  Web --> CW
  API --> CW
```

| Component | Placement | Port |
| --- | --- | --- |
| Application Load Balancer | Public subnets | 443 |
| `bikeup-web` Fargate service | Private subnets | 3000 |
| `bikeup-api` Fargate service | Private subnets | 9090 |
| RDS PostgreSQL | Private subnets | 5432 |
| Cloud Map / ECS Service Connect namespace `bikeup.local` | VPC | DNS |

Browsers talk only to the load balancer. The web tasks call the API through Service Connect DNS `api.bikeup.local:9090`.

## Images

Build and push the same Dockerfiles used locally:

```bash
aws ecr create-repository --repository-name bikeup-api
aws ecr create-repository --repository-name bikeup-web

aws ecr get-login-password --region us-west-2 \
  | docker login --username AWS --password-stdin 123456789012.dkr.ecr.us-west-2.amazonaws.com

docker build -f Dockerfile.api -t 123456789012.dkr.ecr.us-west-2.amazonaws.com/bikeup-api:latest .
docker build -f Dockerfile.web -t 123456789012.dkr.ecr.us-west-2.amazonaws.com/bikeup-web:latest .
docker push 123456789012.dkr.ecr.us-west-2.amazonaws.com/bikeup-api:latest
docker push 123456789012.dkr.ecr.us-west-2.amazonaws.com/bikeup-web:latest
```

The API image includes `grpc_health_probe` and listens on `:9090`. The web image listens on `0.0.0.0:3000`. Build the images for the same CPU architecture as the task `runtimePlatform`. The sample task definitions use `X86_64`. For Graviton, set `cpuArchitecture` to `ARM64` and push matching images.

## Logging

Both services use structured loggers with three levels:

| Variable | Values | Default | Purpose |
| --- | --- | --- | --- |
| `LOG_LEVEL` | `debug`, `info`, `error` | `info` | Minimum level written to stdout |
| `LOG_FORMAT` | `json`, `text` | `json` | API and migrate output format. Use `json` on ECS |
| `SERVICE_NAME` | string | `bikeup-api` or `bikeup-web` | Field included on every line |

The Go API uses the standard library `log/slog`. The Next.js BFF uses `pino`. Each completed RPC logs at `info`. Validation and auth failures also log at `info` with the gRPC status. Internal failures log at `error`. Request payloads, passwords, tokens, and `DATABASE_URL` stay out of the logs.

Set `LOG_LEVEL=debug` only while diagnosing a task. Health checks stay at `debug` so ALB and ECS probes do not flood CloudWatch at the default `info` level.

Example API line:

```json
{"time":"2026-12-22T18:00:00Z","level":"INFO","msg":"rpc completed","service":"bikeup-api","method":"/bikeup.v1.BikeService/ListBikes","code":"OK","duration_ms":12}
```

Create log groups `/ecs/bikeup-api`, `/ecs/bikeup-web`, and `/ecs/bikeup-migrate`, or leave `awslogs-create-group` enabled in the task definitions.

## Configuration

Copy [deploy/ecs/env.example](../deploy/ecs/env.example) and fill in account-specific values.

### API environment

| Name | Source | Production value |
| --- | --- | --- |
| `GRPC_ADDR` | environment | `:9090` |
| `DATABASE_URL` | Secrets Manager `bikeup/database-url` | `postgres://...@rds-host:5432/bikeup?sslmode=require` |
| `JWT_SECRET` | Secrets Manager `bikeup/jwt-secret` | Long random secret |
| `GOOGLE_CLIENT_ID` | Secrets Manager `bikeup/google-client-id` | Google OAuth client id |
| `GOOGLE_DEV_MODE` | environment | `0` |
| `MIGRATE_ON_START` | environment | `0` |
| `MIGRATIONS_PATH` | environment | `/app/migrations` |
| `JWT_TTL_HOURS` | environment | `2160` |
| `LOG_LEVEL` | environment | `info` |
| `LOG_FORMAT` | environment | `json` |
| `SERVICE_NAME` | environment | `bikeup-api` |

`GOOGLE_DEV_MODE` must stay off in ECS. Local `dev:<email>` Google tokens are for development only.

### Web environment

| Name | Source | Production value |
| --- | --- | --- |
| `NODE_ENV` | environment | `production` |
| `HOSTNAME` | environment | `0.0.0.0` |
| `PORT` | environment | `3000` |
| `PROTO_DIR` | environment | `/proto` |
| `GRPC_ADDR` | environment | `api.bikeup.local:9090` |
| `LOG_LEVEL` | environment | `info` |
| `SERVICE_NAME` | environment | `bikeup-web` |

The web service does not receive database credentials or the JWT signing secret.

## Secrets

Store secrets as plaintext strings in Secrets Manager:

```bash
aws secretsmanager create-secret --name bikeup/database-url \
  --secret-string 'postgres://bikeup:REPLACE@bikeup.xxxx.us-west-2.rds.amazonaws.com:5432/bikeup?sslmode=require'
aws secretsmanager create-secret --name bikeup/jwt-secret \
  --secret-string 'REPLACE_WITH_LONG_RANDOM_SECRET'
aws secretsmanager create-secret --name bikeup/google-client-id \
  --secret-string 'REPLACE.apps.googleusercontent.com'
```

The ECS execution role reads those secrets and injects them as container environment variables. See [deploy/ecs/execution-role-policy.json](../deploy/ecs/execution-role-policy.json).

## IAM

| Role | Trust | Permissions |
| --- | --- | --- |
| `bikeup-ecs-execution` | `ecs-tasks.amazonaws.com` | Pull ECR images, write CloudWatch Logs, read BikeUp secrets |
| `bikeup-api-task` | `ecs-tasks.amazonaws.com` | No extra AWS APIs required for the current app |
| `bikeup-web-task` | `ecs-tasks.amazonaws.com` | No extra AWS APIs required for the current app |

Attach `AmazonECSTaskExecutionRolePolicy` if you prefer the managed baseline, then add the Secrets Manager statement from the execution role policy.

## Network and security groups

| Security group | Inbound | Source |
| --- | --- | --- |
| `sg-bikeup-alb` | TCP 443 | Internet, or your allowed CIDR |
| `sg-bikeup-web` | TCP 3000 | `sg-bikeup-alb` |
| `sg-bikeup-api` | TCP 9090 | `sg-bikeup-web` |
| `sg-bikeup-rds` | TCP 5432 | `sg-bikeup-api` |

Fargate tasks use `awsvpc` networking in private subnets with outbound access through a NAT gateway so they can pull images, read secrets, and write logs. RDS stays private.

## Health checks

| Target | Check |
| --- | --- |
| API container | `/usr/local/bin/grpc_health_probe -addr=:9090` |
| Web container | `GET http://127.0.0.1:3000/api/health` |
| ALB target group | `GET /api/health`, success codes `200` |

`/api/health` returns 200 only when the BFF can complete a gRPC health check against the API. A 503 from that path takes the web task out of the load balancer.

The API also serves the standard `grpc.health.v1.Health` service. Those RPCs are public so probes do not need a JWT.

## Database and migrations

Create an RDS PostgreSQL 16 instance. Enable storage encryption. Require TLS in `DATABASE_URL` with `sslmode=require`.

Run schema changes as a one-off Fargate task before the API service rolls forward:

```bash
aws ecs register-task-definition --cli-input-json file://deploy/ecs/migrate-task-definition.json
aws ecs run-task \
  --cluster bikeup \
  --launch-type FARGATE \
  --task-definition bikeup-migrate \
  --network-configuration "awsvpcConfiguration={subnets=[subnet-private-a,subnet-private-b],securityGroups=[sg-bikeup-api],assignPublicIp=DISABLED}"
```

Keep `MIGRATE_ON_START=0` on the API service so two tasks do not race the same migration. To roll back, run the same task with command `bikeup-migrate down`.

## Register and run

Create the cluster, namespace, roles, and load balancer first. Then:

```bash
aws ecs register-task-definition --cli-input-json file://deploy/ecs/api-task-definition.json
aws ecs register-task-definition --cli-input-json file://deploy/ecs/web-task-definition.json
aws ecs create-service --cli-input-json file://deploy/ecs/api-service.json
aws ecs create-service --cli-input-json file://deploy/ecs/web-service.json
```

Start the API service before the web service. The web target group health check depends on API readiness.

Suggested starting size:

| Service | CPU | Memory | Desired count |
| --- | --- | --- | --- |
| API | 256 | 512 | 2 |
| Web | 512 | 1024 | 2 |

Raise counts behind the ALB and Service Connect as traffic grows. Keep at least two tasks per service for rolling deploys.

## Load balancer

- Listener: HTTPS 443 with an ACM certificate.
- Target type: `ip`, because Fargate uses `awsvpc`.
- Target group protocol: HTTP, port 3000.
- Health check path: `/api/health`.
- Idle timeout: 60 seconds is enough for the current JSON BFF calls.

TLS terminates at the ALB. Traffic from the ALB to web tasks can stay HTTP inside the VPC. gRPC between web and API stays on the private Service Connect network.

## Deploy checklist

1. Push new `bikeup-api` and `bikeup-web` images.
2. Run the migrate task and wait for exit code 0.
3. Register new task definition revisions with the new image tags.
4. Update `bikeup-api`, then `bikeup-web`.
5. Confirm CloudWatch logs show `starting bikeup api` and `bikeup api listening`.
6. Confirm `https://<alb-dns>/api/health` returns `{"ok":true}`.
7. Sign in through the public site and confirm bike list loads.

## Related documents

- [architecture.md](architecture.md)
- [auth.md](auth.md)
- [migrations.md](migrations.md)
- [frontend.md](frontend.md)
