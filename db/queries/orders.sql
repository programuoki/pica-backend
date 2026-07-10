-- name: CreateOrder :one
INSERT INTO orders (user_id, total_cents, status, table_number)
VALUES (?, ?, 'pending', ?)
    RETURNING id, user_id, total_cents, status, table_number, created_at;

-- name: AddOrderItem :exec
INSERT INTO order_items (order_id, menu_item_id, name, price_cents, quantity)
VALUES (?, ?, ?, ?, ?);

-- name: GetOrdersByUser :many
SELECT id, user_id, total_cents, status, table_number, created_at
FROM orders
WHERE user_id = ?
ORDER BY created_at DESC;

-- name: GetOrderItems :many
SELECT id, order_id, menu_item_id, name, price_cents, quantity
FROM order_items
WHERE order_id = ?;