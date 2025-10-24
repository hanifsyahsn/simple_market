CREATE TABLE "jobs" (
                        "id" serial PRIMARY KEY,
                        "job_id" varchar NOT NULL,
                        "status" varchar NOT NULL,
                        "progress" bigint NOT NULL,
                        "processed" bigint NOT NULL,
                        "total" bigint NOT NULL
);