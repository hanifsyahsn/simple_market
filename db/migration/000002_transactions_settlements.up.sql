CREATE TABLE "transactions" (
                                "id" bigserial PRIMARY KEY,
                                "merchant_id" bigint NOT NULL,
                                "amount_cents" bigint NOT NULL,
                                "fee_cents" bigint NOT NULL,
                                "status" varchar NOT NULL,
                                "paid_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "settlements" (
                               "id" bigserial PRIMARY KEY,
                               "merchant_id" bigint UNIQUE NOT NULL,
                               "date" timestamptz UNIQUE NOT NULL DEFAULT (now()),
                               "gross_cents" bigint NOT NULL,
                               "fee_cents" bigint NOT NULL,
                               "net_cents" bigint NOT NULL,
                               "txn_count" bigint NOT NULL,
                               "generated_at" timestamptz NOT NULL DEFAULT (now()),
                               "unique_run_id" bigint NOT NULL
);

CREATE INDEX ON "transactions" ("paid_at");