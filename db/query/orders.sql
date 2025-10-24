-- name: ListOrders :many
SELECT * FROM orders
ORDER BY id
LIMIT $1
OFFSET $2;

-- name: CreateOrder :one
INSERT INTO orders (buyer_id, product_id, quantity) VALUES ($1, $2, $3) RETURNING *;

-- name: GetOrder :one
SELECT * FROM orders
WHERE id = $1
LIMIT 1;
