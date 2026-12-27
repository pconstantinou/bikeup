# ADR 0001: Go gRPC backend

## Status

Accepted

## Context

BikeUp needs a backend that exposes account, bike, and maintenance services. The product request asks for a Golang application that exposes services using gRPC.

## Decision

The system of record is a Go process that serves gRPC APIs. Business rules, authorization, and persistence live in that process.

## Consequences

- Service contracts are protobuf definitions.
- Internal and future non-browser clients can call gRPC directly.
- The browser needs a proxy, because it does not speak native gRPC cleanly. See [0003-nextjs-bff.md](0003-nextjs-bff.md).
- Auth is enforced with a gRPC interceptor that reads bearer tokens.
