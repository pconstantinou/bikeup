# ADR 0007: UI distance units, miles in the backend

## Status

Accepted

## Context

Riders may think in miles or kilometers. The spreadsheet, API, and maintenance math already use miles. Mixing units in storage would make due and overdue calculations harder to audit.

## Decision

The Go API, BFF, and PostgreSQL always use miles. The React UI has an Account setting that switches display and form input between miles and kilometers. The choice lives in the browser. Kilometer values are converted to miles before each request, using `1 mile = 1.609344 kilometers`.

## Consequences

- Backend contracts and stored rows stay in miles.
- The UI must convert every displayed distance and every distance input.
- Changing the setting does not rewrite stored data.
