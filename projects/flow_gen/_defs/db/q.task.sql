-- name: InsertFlowStory :one
INSERT INTO flow_story (flow_run_id, position, story_name, story_definition, story_aim)
VALUES (?, ?, ?, ?, ?)
RETURNING id;

-- name: ListFlowStories :many
SELECT * FROM flow_story
WHERE flow_run_id = ?
ORDER BY position;

-- name: DeleteFlowStories :exec
DELETE FROM flow_story
WHERE flow_run_id = ?;

-- name: InsertFlowTask :one
INSERT INTO flow_task (flow_run_id, story_id, position, task_name, task_definition)
VALUES (?, ?, ?, ?, ?)
RETURNING id;

-- name: ListFlowTasksByStory :many
SELECT * FROM flow_task
WHERE story_id = ?
ORDER BY position;

-- name: DeleteFlowTasks :exec
DELETE FROM flow_task
WHERE flow_run_id = ?;

-- name: StartFlowTask :exec
UPDATE flow_task
SET task_status = 'running', attempts = attempts + 1, error = ''
WHERE id = ?;

-- name: FinishFlowTask :exec
UPDATE flow_task
SET task_status = ?, error = ?
WHERE id = ?;
