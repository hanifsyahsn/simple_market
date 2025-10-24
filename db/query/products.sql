-- name: GetProductForUpdate :one
SELECT * FROM products
WHERE id = $1 LIMIT 1
FOR UPDATE;

-- name: UpdateProduct :exec
UPDATE products SET stocks = $2
WHERE id = $1;

-- name: GetProduct :one
SELECT * FROM products
WHERE id = $1 LIMIT 1;

-- name: CreateProduct :one
INSERT INTO products(product_name, stocks) VALUES ($1, $2) RETURNING *;