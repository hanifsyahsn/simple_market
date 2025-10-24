-- name: CreateJob :one
INSERT INTO jobs (job_id, status, progress, processed, total) VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: GetJob :one
SELECT * FROM jobs
WHERE job_id = $1
LIMIT 1;

-- name: UpdateJob :exec
UPDATE jobs SET status = $1, progress = $2, processed = $3, total = $4
WHERE job_id = $5;

-- name: UpdateJobStatus :exec
UPDATE jobs SET status = $1
WHERE job_id = $2;

-- name: UpdateJobOnFinished :exec
UPDATE jobs SET status = $1, download_url = $3
WHERE job_id = $2;

-- name: UpdateResultPathJob :exec
UPDATE jobs SET result_path = $1
WHERE job_id = $2;