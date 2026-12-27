-- name: UpsertCatalogItem :one
INSERT INTO recommended_maintenance (owner_id, component, miles_frequency)
VALUES ($1, $2, $3)
ON CONFLICT (owner_id, lower(component))
DO UPDATE SET
  miles_frequency = EXCLUDED.miles_frequency,
  component = EXCLUDED.component,
  updated_at = now()
RETURNING id, owner_id, component, miles_frequency;

-- name: ListCatalog :many
SELECT id, owner_id, component, miles_frequency
FROM recommended_maintenance
WHERE owner_id = $1
ORDER BY component;

-- name: GetCatalogItemForOwner :one
SELECT id, owner_id, component, miles_frequency
FROM recommended_maintenance
WHERE id = $1 AND owner_id = $2;
