# ADR 0005: Per-user recommended maintenance catalog

## Status

Accepted

## Context

The spreadsheet has one Components catalog of name plus mileage frequency. BikeUp supports many bikes per rider. The catalog could be global, per user, or per bike.

## Decision

Recommended maintenance is per user. One catalog applies to every bike owned by that user. `RecommendedMaintenance` upserts a component interval for the authenticated user. `PerformMaintenance` refers to a catalog component id.

## Consequences

- The spreadsheet model maps directly: one catalog, many service events.
- A rider with a road bike and a gravel bike shares intervals unless a later product change adds per-bike overrides.
- Upcoming maintenance for a bike joins that bike's history to the owner's catalog.
- Deleting a catalog component is deferred so history rows keep a valid component reference.
