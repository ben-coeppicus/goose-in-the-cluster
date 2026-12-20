-- name: CreateProvisionJob :one
INSERT INTO provision_jobs (
    id, provider, state, progress, stage, spec, confirmation_token,
    stack_name, kubeconfig_path, cluster_ref, error, created_at, started_at, finished_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetProvisionJob :one
SELECT * FROM provision_jobs WHERE id = ?;

-- name: ListProvisionJobs :many
SELECT * FROM provision_jobs ORDER BY created_at DESC;

-- name: StartProvisionJob :exec
UPDATE provision_jobs SET state = ?, started_at = ? WHERE id = ?;

-- name: UpdateProvisionJobProgress :exec
UPDATE provision_jobs SET state = ?, progress = ?, stage = ? WHERE id = ?;

-- name: FinishProvisionJob :exec
UPDATE provision_jobs
SET state = ?, progress = ?, stage = ?, kubeconfig_path = ?, cluster_ref = ?, error = ?, finished_at = ?
WHERE id = ?;

-- name: DeleteProvisionJob :exec
DELETE FROM provision_jobs WHERE id = ?;