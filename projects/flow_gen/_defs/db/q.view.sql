-- name: ViewListStepFiles :many
SELECT * FROM file_versions WHERE step_id = sqlc.arg(step_id) ORDER BY kind, path, version DESC;

-- name: ViewHeadFiles :many
SELECT * FROM file_versions
WHERE version = (SELECT MAX(v2.version) FROM file_versions v2 WHERE v2.path = file_versions.path)
ORDER BY step_id, kind, path;

-- name: ViewListStepRefs :many
SELECT r.step_id, r.role, r.file_version_id, f.path, f.version, f.version_key, f.meta
FROM step_run_refs r JOIN file_versions f ON f.id = r.file_version_id
WHERE r.flow_run_id = sqlc.arg(flow_run_id) ORDER BY r.step_id, r.role;

-- name: ViewListAICalls :many
SELECT * FROM ai_calls WHERE flow_run_id = sqlc.arg(flow_run_id) AND step_id = sqlc.arg(step_id) ORDER BY task_id, seq;

-- name: ViewSearchVersions :many
SELECT * FROM file_versions
WHERE path LIKE ?1 OR meta LIKE ?1 OR version_key LIKE ?1
ORDER BY path, version DESC LIMIT 200;

-- name: ViewStepVersionCounts :many
SELECT step_id, CAST(COUNT(*) AS INTEGER) AS versions, CAST(MAX(version) AS INTEGER) AS head
FROM file_versions GROUP BY step_id ORDER BY step_id;
