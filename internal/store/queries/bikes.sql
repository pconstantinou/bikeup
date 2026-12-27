-- name: CreateBike :one
INSERT INTO bikes (owner_id, name, brand, current_miles)
VALUES ($1, $2, $3, $4)
RETURNING id, owner_id, name, brand, current_miles;

-- name: GetBikeForOwner :one
SELECT id, owner_id, name, brand, current_miles
FROM bikes
WHERE id = $1 AND owner_id = $2;

-- name: ListBikes :many
SELECT id, owner_id, name, brand, current_miles
FROM bikes
WHERE owner_id = $1
ORDER BY name, created_at;

-- name: UpdateBike :one
UPDATE bikes
SET name = $3, brand = $4, updated_at = now()
WHERE id = $1 AND owner_id = $2
RETURNING id, owner_id, name, brand, current_miles;

-- name: UpdateMileage :one
UPDATE bikes
SET current_miles = $3, updated_at = now()
WHERE id = $1 AND owner_id = $2
RETURNING id, owner_id, name, brand, current_miles;
