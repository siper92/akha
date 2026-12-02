-- name: InsertFlowRun :one
INSERT INTO flow_run (name) VALUES (?)
RETURNING *;

-- name: GetFlowRunByName :one
SELECT * FROM flow_run
WHERE name = ?;

-- name: ReopenFlowRun :exec
UPDATE flow_run
SET status = 'running', error = '', end_time = NULL
WHERE id = ?;

-- name: FinishFlowRun :exec
UPDATE flow_run
SET status = ?, error = ?, end_time = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: StartFlowStep :exec
INSERT INTO flow_step (flow_run_id, step_id, input_file_path, output_file_path)
VALUES (?, ?, ?, ?)
ON CONFLICT (flow_run_id, step_id) DO UPDATE
SET input_file_path = excluded.input_file_path,
    output_file_path = excluded.output_file_path,
    status = 'running',
    error = '',
    start_time = CURRENT_TIMESTAMP,
    end_time = NULL;

-- name: FinishFlowStep :exec
UPDATE flow_step
SET status = ?, error = ?, end_time = CURRENT_TIMESTAMP
WHERE flow_run_id = ? AND step_id = ?;

-- name: ListFlowSteps :many
SELECT * FROM flow_step
WHERE flow_run_id = ?
ORDER BY id;
