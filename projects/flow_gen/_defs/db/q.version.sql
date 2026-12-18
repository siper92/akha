-- name: InsertRunContext :one
INSERT INTO run_contexts (name, kind) VALUES (sqlc.arg(name), sqlc.arg(kind))
ON CONFLICT(name) DO UPDATE SET kind = excluded.kind RETURNING *;

-- name: GetRunContextByName :one
SELECT * FROM run_contexts WHERE name = sqlc.arg(name);

-- name: ListRunContexts :many
SELECT * FROM run_contexts ORDER BY id;

-- name: NextFileVersion :one
SELECT CAST(COALESCE(MAX(version), 0) + 1 AS INTEGER) AS next_version FROM file_versions WHERE path = sqlc.arg(path);

-- name: InsertFileVersion :one
INSERT INTO file_versions (run_context_id, path, version, step_id, kind, version_key, meta, checksum, snapshot_path)
VALUES (sqlc.arg(run_context_id), sqlc.arg(path), sqlc.arg(version), sqlc.arg(step_id), sqlc.arg(kind), sqlc.arg(version_key), sqlc.arg(meta), sqlc.arg(checksum), sqlc.arg(snapshot_path))
RETURNING *;

-- name: LatestFileVersion :one
SELECT * FROM file_versions WHERE path = sqlc.arg(path) ORDER BY version DESC LIMIT 1;

-- name: GetFileVersion :one
SELECT * FROM file_versions WHERE path = sqlc.arg(path) AND version = sqlc.arg(version);

-- name: ListFileVersions :many
SELECT * FROM file_versions WHERE path = sqlc.arg(path) ORDER BY version DESC;

-- name: UpsertStepRunRef :exec
INSERT INTO step_run_refs (flow_run_id, step_id, role, file_version_id)
VALUES (sqlc.arg(flow_run_id), sqlc.arg(step_id), sqlc.arg(role), sqlc.arg(file_version_id))
ON CONFLICT(flow_run_id, step_id, role) DO UPDATE SET file_version_id = excluded.file_version_id;

-- name: InsertAICall :exec
INSERT INTO ai_calls (flow_run_id, step_id, task_id, seq, model, input_tokens, output_tokens, cache_read_tokens, cache_write_tokens, tool_calls, rounds, duration_ms, error, request_path, response_path)
VALUES (sqlc.arg(flow_run_id), sqlc.arg(step_id), sqlc.arg(task_id), sqlc.arg(seq), sqlc.arg(model), sqlc.arg(input_tokens), sqlc.arg(output_tokens), sqlc.arg(cache_read_tokens), sqlc.arg(cache_write_tokens), sqlc.arg(tool_calls), sqlc.arg(rounds), sqlc.arg(duration_ms), sqlc.arg(error), sqlc.arg(request_path), sqlc.arg(response_path));
