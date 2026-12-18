-- One execution of a flow
CREATE TABLE IF NOT EXISTS flow_run (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE,
  status TEXT NOT NULL DEFAULT 'running' CHECK (status IN ('running', 'completed', 'failed')),
  error TEXT NOT NULL DEFAULT '',
  start_time TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  end_time TIMESTAMP
);

-- Step of a run, content is in the exec folder of the run
CREATE TABLE IF NOT EXISTS flow_step (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  flow_run_id INTEGER NOT NULL REFERENCES flow_run(id),
  step_id TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'running' CHECK (status IN ('running', 'completed', 'failed')),
  error TEXT NOT NULL DEFAULT '',
  start_time TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  end_time TIMESTAMP,
  UNIQUE (flow_run_id, step_id)
);

-- Story of a run
CREATE TABLE IF NOT EXISTS flow_story (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  flow_run_id INTEGER NOT NULL REFERENCES flow_run(id),
  position INTEGER NOT NULL,
  story_name TEXT NOT NULL,
  story_definition TEXT NOT NULL,
  story_aim TEXT NOT NULL
);

-- Task of a story
CREATE TABLE IF NOT EXISTS flow_task (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  flow_run_id INTEGER NOT NULL REFERENCES flow_run(id),
  story_id INTEGER NOT NULL REFERENCES flow_story(id),
  position INTEGER NOT NULL,
  task_name TEXT NOT NULL,
  task_definition TEXT NOT NULL,
  task_status TEXT NOT NULL DEFAULT 'pending' CHECK (task_status IN ('pending', 'running', 'completed', 'failed')),
  error TEXT NOT NULL DEFAULT '',
  attempts INTEGER NOT NULL DEFAULT 0
);

-- Metrics of a flow, step or task
CREATE TABLE IF NOT EXISTS metrics (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  flow_run_id INTEGER NOT NULL REFERENCES flow_run(id),
  step_id TEXT NOT NULL DEFAULT '',
  task_id INTEGER REFERENCES flow_task(id),
  metric_name TEXT NOT NULL,
  metric_value REAL NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indices for performance
CREATE INDEX IF NOT EXISTS idx_flow_story_run ON flow_story(flow_run_id);
CREATE INDEX IF NOT EXISTS idx_flow_task_story ON flow_task(story_id);
CREATE INDEX IF NOT EXISTS idx_metrics_run ON metrics(flow_run_id);

CREATE TABLE IF NOT EXISTS run_contexts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    kind TEXT NOT NULL DEFAULT 'site',
    layout_version INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS file_versions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    run_context_id INTEGER NOT NULL REFERENCES run_contexts(id),
    path TEXT NOT NULL,
    version INTEGER NOT NULL,
    step_id TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL DEFAULT '',
    version_key TEXT NOT NULL,
    meta TEXT NOT NULL DEFAULT '',
    checksum TEXT NOT NULL,
    snapshot_path TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (path, version)
);
CREATE INDEX IF NOT EXISTS idx_file_versions_step ON file_versions (step_id, kind);

CREATE TABLE IF NOT EXISTS step_run_refs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    flow_run_id INTEGER NOT NULL,
    step_id TEXT NOT NULL,
    role TEXT NOT NULL,
    file_version_id INTEGER NOT NULL REFERENCES file_versions(id),
    UNIQUE (flow_run_id, step_id, role)
);

CREATE TABLE IF NOT EXISTS ai_calls (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    flow_run_id INTEGER NOT NULL,
    step_id TEXT NOT NULL,
    task_id INTEGER NOT NULL DEFAULT 0,
    seq INTEGER NOT NULL,
    model TEXT NOT NULL DEFAULT '',
    input_tokens INTEGER NOT NULL DEFAULT 0,
    output_tokens INTEGER NOT NULL DEFAULT 0,
    cache_read_tokens INTEGER NOT NULL DEFAULT 0,
    cache_write_tokens INTEGER NOT NULL DEFAULT 0,
    tool_calls INTEGER NOT NULL DEFAULT 0,
    rounds INTEGER NOT NULL DEFAULT 0,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    error TEXT NOT NULL DEFAULT '',
    request_path TEXT NOT NULL,
    response_path TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (flow_run_id, step_id, task_id, seq)
);
