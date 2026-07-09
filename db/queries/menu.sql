-- name: GetMenu :many
SELECT id, name, description, price_cents, category, image_url
FROM menu_items;

-- name: GetMenuItem :one
SELECT id, name, description, price_cents, category, image_url
FROM menu_items
WHERE id = ?;

-- name: CreateMenuItem :one
INSERT INTO menu_items (name, description, price_cents, category, image_url)
VALUES (?, ?, ?, ?, ?)
    RETURNING *;