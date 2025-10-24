-- name: ListSettlements :many
SELECT * FROM settlements
ORDER BY id
LIMIT $1
OFFSET $2;

-- name: UpsertSettlements :exec
INSERT INTO settlements (merchant_id, date, gross_cents, fee_cents, net_cents, txn_count, generated_at, unique_run_id)
SELECT
    unnest($1::bigint[]),
    unnest($2::date[]),
    unnest($3::bigint[]),
    unnest($4::bigint[]),
    unnest($5::bigint[]),
    unnest($6::bigint[]),
    unnest($7::timestamp[]),
    unnest($8::text[])
    ON CONFLICT (merchant_id, date)
DO UPDATE SET
    gross_cents = EXCLUDED.gross_cents,
    fee_cents = EXCLUDED.fee_cents,
    net_cents = EXCLUDED.net_cents,
    txn_count = EXCLUDED.txn_count,
    generated_at = EXCLUDED.generated_at;