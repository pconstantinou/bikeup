# ADR 0002: JWT bearer tokens for user identity

## Status

Accepted

## Context

Authenticated API calls must know which rider is calling. The product request asks to use the bearer token to provide user identity. BikeUp also supports password login and Login with Google.

## Decision

After `CreateAccount`, `Login`, or `LoginWithGoogle`, BikeUp issues its own JWT. Clients send `Authorization: Bearer <token>`. The Go interceptor validates the token and puts the user id in request context. Handlers never take a user id from the client.

Google ID tokens are accepted only on `LoginWithGoogle`. They are not used as the bearer token for bike and maintenance RPCs.

## Consequences

- One identity format for password and Google users.
- The BFF forwards the BikeUp token and does not mint its own.
- Token theft is a session compromise. Use HTTPS in deployed environments and a bounded token lifetime. The default lifetime is 90 days so a rider can stay signed in across browser restarts.
- The UI keeps the token in `localStorage`. Logout is client-side deletion of that token.
