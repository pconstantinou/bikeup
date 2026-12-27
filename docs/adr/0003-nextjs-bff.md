# ADR 0003: Next.js BFF in front of gRPC

## Status

Accepted

## Context

The UI is a responsive React app. The backend is gRPC. Browser JavaScript cannot call native gRPC without extra protocols such as gRPC-Web and a translating proxy. The product request allows React APIs to use server-side libraries that proxy browser requests.

## Decision

A Next.js server hosts the React UI and JSON HTTP routes. Those routes call the Go gRPC API with server-side clients and forward the rider's bearer token.

## Consequences

- The browser contract is HTTPS JSON.
- The backend contract stays gRPC.
- Next.js holds server-only configuration such as the gRPC address.
- Upcoming-maintenance math stays in the Go API. The BFF does not recompute it.
