# Authentication and identity

BikeUp issues its own bearer tokens. Clients send `Authorization: Bearer <token>` on authenticated calls. The Go API resolves the user from that token. Request payloads do not include a user id.

## Public RPCs

These RPCs do not require a bearer token:

| RPC | Purpose |
| --- | --- |
| `CreateAccount` | Register with email and password. Returns a BikeUp JWT. |
| `Login` | Authenticate with email and password. Returns a BikeUp JWT. |
| `LoginWithGoogle` | Accept a Google ID token. Create or link the account. Returns a BikeUp JWT. |
| `grpc.health.v1.Health/Check` | ECS and container health probes. | |

## Authenticated RPCs

Every other RPC requires a valid BikeUp JWT:

- `GetAccount`
- `CreateBike`
- `UpdateBike`
- `UpdateMileage`
- `PerformMaintenance`
- `ListMaintenanceHistory`
- `ListBikes`
- `RecommendedMaintenance`
- `ListRecommendedMaintenance`
- `ListUpcomingMaintenanceForBike`

The interceptor rejects a missing, expired, or invalid token with `UNAUTHENTICATED`.

## CreateAccount

1. Normalize email to lowercase.
2. Reject a duplicate email with `ALREADY_EXISTS`.
3. Hash the password with a memory-hard algorithm such as Argon2id or bcrypt.
4. Insert the user with a null `google_sub`.
5. Return a signed JWT and a public user profile.

Password rules for the first implementation: minimum length 8, no composition rules beyond that.

## Login

1. Look up the user by email.
2. If the user has no password hash (Google-only account), return `UNAUTHENTICATED` and let the UI offer Google login.
3. Compare the password to the stored hash.
4. On success, return a signed JWT and a public user profile.
5. On failure, return `UNAUTHENTICATED` without saying whether the email exists.

## Login with Google

1. The UI obtains a Google ID token through Google Identity Services.
2. The BFF forwards that ID token to `LoginWithGoogle`.
3. The API verifies the token with Google: signature, audience (BikeUp client id), expiry, and `email_verified`.
4. If a user exists with that `google_sub`, issue a BikeUp JWT.
5. Else if a user exists with the verified email, attach `google_sub` to that user and issue a BikeUp JWT.
6. Else create a user with the verified email, `google_sub`, and a null password hash, then issue a BikeUp JWT.

Google login creates or links an account by verified email. BikeUp does not accept an unverified Google email.

## JWT

BikeUp access tokens are JWTs signed by the API.

| Claim | Meaning |
| --- | --- |
| `sub` | BikeUp user id |
| `email` | Account email |
| `iat` | Issued-at time |
| `exp` | Expiry time |
| `iss` | `bikeup` |

Default lifetime: 90 days (`JWT_TTL_HOURS=2160`). The UI stores the access token and user profile in `localStorage` so the session survives browser restarts. It sends the token on every BFF call. The BFF copies it into gRPC metadata as `authorization: Bearer <token>`.

The signing key lives in server configuration. It is not committed to the repository.

## gRPC interceptor

```mermaid
flowchart TD
  Incoming[IncomingRPC]
  Public{PublicMethod}
  Header{BearerTokenPresent}
  Valid{TokenValid}
  Context[AttachUserIdToContext]
  Handler[ServiceHandler]
  Deny[UNAUTHENTICATED]

  Incoming --> Public
  Public -->|yes| Handler
  Public -->|no| Header
  Header -->|no| Deny
  Header -->|yes| Valid
  Valid -->|no| Deny
  Valid -->|yes| Context
  Context --> Handler
```

Handlers read the user id from context. They never trust a user id from the client.

## Authorization

Authentication identifies the user. Authorization is ownership:

- Bike reads and writes succeed only when `bikes.owner_id` equals the token user id.
- Catalog reads and writes are always filtered by the token user id.
- A bike id that belongs to another user returns `NOT_FOUND`, not `PERMISSION_DENIED`, so the API does not confirm that the id exists.

## Browser session

The React app treats the JWT as the session. After login it stores the token in `localStorage` and calls authenticated BFF routes. On the home page, a stored token is checked with `GetAccount`. A valid token forwards the rider to the bike list. An invalid or expired token is cleared and the landing page stays visible. The Account screen loads `GetAccount` for the email and creation date. Sign out asks for confirmation, then deletes the local token. The first implementation does not keep a server-side session table.

## Related documents

- [api.md](api.md)
- [architecture.md](architecture.md)
- [adr/0002-jwt-bearer-auth.md](adr/0002-jwt-bearer-auth.md)
