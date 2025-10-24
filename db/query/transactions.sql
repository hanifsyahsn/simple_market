-- name: ListTransactionsByDate :many
SELECT *
FROM transactions
WHERE status = $3
  AND paid_at >= $1
  AND paid_at <= $2
ORDER BY paid_at
    LIMIT $4
OFFSET $5;


-- name: CountTransactions :one
SELECT COUNT(paid_at) from transactions WHERE status = $1;