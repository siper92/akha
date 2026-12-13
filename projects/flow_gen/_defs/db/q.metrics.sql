-- name: InsertMetric :exec
INSERT INTO metrics (flow_run_id, step_id, task_id, metric_name, metric_value)
VALUES (?, ?, ?, ?, ?);

-- name: ListMetrics :many
SELECT * FROM metrics
WHERE flow_run_id = ?
ORDER BY id;
