CREATE TABLE "products" (
                            "id" bigserial PRIMARY KEY,
                            "product_name" varchar NOT NULL,
                            "stocks" bigint NOT NULL,
                            "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "orders" (
                         "id" bigserial PRIMARY KEY,
                         "buyer_id" bigint NOT NULL,
                         "product_id" bigint NOT NULL,
                         "quantity" bigint NOT NULL,
                         "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE INDEX ON "products" ("id");

CREATE INDEX ON "orders" ("id");

ALTER TABLE "orders" ADD FOREIGN KEY ("product_id") REFERENCES "products" ("id");
