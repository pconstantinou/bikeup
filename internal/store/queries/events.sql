-- name: InsertEvent :one
INSERT INTO maintenance_events (bike_id, component_id, miles, performed_at)
VALUES ($1, $2, $3, $4)
RETURNING id, bike_id, component_id, miles, performed_at, created_at;

-- name: ListHistory :many
SELECT
  e.id,
  e.bike_id,
  e.component_id,
  c.component,
  e.miles,
  c.miles_frequency,
  e.performed_at,
  e.created_at
FROM maintenance_events e
JOIN recommended_maintenance c ON c.id = e.component_id
WHERE e.bike_id = $1
ORDER BY e.miles DESC, e.performed_at DESC NULLS LAST, e.created_at DESC;

-- name: LatestEvents :many
SELECT DISTINCT ON (e.component_id)
  e.id,
  e.bike_id,
  e.component_id,
  c.component,
  e.miles,
  c.miles_frequency,
  e.performed_at,
  e.created_at
FROM maintenance_events e
JOIN recommended_maintenance c ON c.id = e.component_id
WHERE e.bike_id = $1
ORDER BY e.component_id, e.miles DESC, e.performed_at DESC NULLS LAST, e.created_at DESC;
