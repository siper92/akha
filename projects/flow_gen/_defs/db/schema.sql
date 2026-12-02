-- One execution of a flow
CREATE TABLE IF NOT EXISTS flow_run (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE,
  status TEXT NOT NULL DEFAULT 'running' CHECK (status IN ('running', 'completed', 'failed')),
  error TEXT NOT NULL DEFAULT '',
  start_time TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  end_time TIMESTAMP
);

-- Step of a run, content is in the files
CREATE TABLE IF NOT EXISTS flow_step (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  flow_run_id INTEGER NOT NULL REFERENCES flow_run(id),
  step_id TEXT NOT NULL,
  input_file_path TEXT NOT NULL DEFAULT '',
  output_file_path TEXT NOT NULL DEFAULT '',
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
