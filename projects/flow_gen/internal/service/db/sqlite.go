package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"github.com/siper92/akha/projects/flow_gen"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
)

var _ Store = (*SQLite)(nil)

type SQLite struct {
	conn *sql.DB
	q    *db_sdk.Queries
}

func Open(ctx context.Context, path string) (*SQLite, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("db: create dir: %w", err)
	}

	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("db: open %s: %w", path, err)
	}
	conn.SetMaxOpenConns(1)

	if _, err := conn.ExecContext(ctx, flow_gen.Schema); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("db: schema: %w", err)
	}

	return &SQLite{conn: conn, q: db_sdk.New(conn)}, nil
}

func (s *SQLite) Close() error { return s.conn.Close() }

func (s *SQLite) CreateRun(ctx context.Context, name string) (db_sdk.FlowRun, error) {
	run, err := s.q.InsertFlowRun(ctx, name)
	return run, wrap("create run", err)
}

func (s *SQLite) Run(ctx context.Context, name string) (db_sdk.FlowRun, error) {
	run, err := s.q.GetFlowRunByName(ctx, name)
	if errors.Is(err, sql.ErrNoRows) {
		return run, fmt.Errorf("%w: run %s", ErrNotFound, name)
	}
	return run, wrap("get run", err)
}

func (s *SQLite) ReopenRun(ctx context.Context, runID int64) error {
	return wrap("reopen run", s.q.ReopenFlowRun(ctx, runID))
}

func (s *SQLite) FinishRun(ctx context.Context, runID int64, cause error) error {
	status, message := outcome(cause)
	return wrap("finish run", s.q.FinishFlowRun(ctx, db_sdk.FinishFlowRunParams{
		Status: status,
		Error:  message,
		ID:     runID,
	}))
}

func (s *SQLite) StartStep(ctx context.Context, runID int64, stepID, inputPath, outputPath string) error {
	return wrap("start step", s.q.StartFlowStep(ctx, db_sdk.StartFlowStepParams{
		FlowRunID:      runID,
		StepID:         stepID,
		InputFilePath:  inputPath,
		OutputFilePath: outputPath,
	}))
}

func (s *SQLite) FinishStep(ctx context.Context, runID int64, stepID string, cause error) error {
	status, message := outcome(cause)
	return wrap("finish step", s.q.FinishFlowStep(ctx, db_sdk.FinishFlowStepParams{
		Status:    status,
		Error:     message,
		FlowRunID: runID,
		StepID:    stepID,
	}))
}

func (s *SQLite) Steps(ctx context.Context, runID int64) ([]db_sdk.FlowStep, error) {
	steps, err := s.q.ListFlowSteps(ctx, runID)
	return steps, wrap("list steps", err)
}

func (s *SQLite) ReplaceStories(ctx context.Context, runID int64, stories []Story) error {
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return wrap("begin", err)
	}
	defer func() { _ = tx.Rollback() }()

	q := s.q.WithTx(tx)
	if err := q.DeleteFlowTasks(ctx, runID); err != nil {
		return wrap("delete tasks", err)
	}
	if err := q.DeleteFlowStories(ctx, runID); err != nil {
		return wrap("delete stories", err)
	}
	for i, story := range stories {
		if err := insertStory(ctx, q, runID, int64(i+1), story); err != nil {
			return err
		}
	}

	return wrap("commit", tx.Commit())
}

func insertStory(ctx context.Context, q *db_sdk.Queries, runID, position int64, story Story) error {
	storyID, err := q.InsertFlowStory(ctx, db_sdk.InsertFlowStoryParams{
		FlowRunID:       runID,
		Position:        position,
		StoryName:       story.Name,
		StoryDefinition: story.Definition,
		StoryAim:        story.Aim,
	})
	if err != nil {
		return wrap("insert story", err)
	}

	for i, task := range story.Tasks {
		if _, err := q.InsertFlowTask(ctx, db_sdk.InsertFlowTaskParams{
			FlowRunID:      runID,
			StoryID:        storyID,
			Position:       int64(i + 1),
			TaskName:       task.Name,
			TaskDefinition: task.Definition,
		}); err != nil {
			return wrap("insert task", err)
		}
	}
	return nil
}

func (s *SQLite) Stories(ctx context.Context, runID int64) ([]db_sdk.FlowStory, error) {
	stories, err := s.q.ListFlowStories(ctx, runID)
	return stories, wrap("list stories", err)
}

func (s *SQLite) Tasks(ctx context.Context, storyID int64) ([]db_sdk.FlowTask, error) {
	tasks, err := s.q.ListFlowTasksByStory(ctx, storyID)
	return tasks, wrap("list tasks", err)
}

func (s *SQLite) StartTask(ctx context.Context, taskID int64) error {
	return wrap("start task", s.q.StartFlowTask(ctx, taskID))
}

func (s *SQLite) FinishTask(ctx context.Context, taskID int64, cause error) error {
	status, message := outcome(cause)
	return wrap("finish task", s.q.FinishFlowTask(ctx, db_sdk.FinishFlowTaskParams{
		TaskStatus: status,
		Error:      message,
		ID:         taskID,
	}))
}

func (s *SQLite) AddMetric(ctx context.Context, runID int64, stepID string, taskID int64, name string, value float64) error {
	return wrap("add metric", s.q.InsertMetric(ctx, db_sdk.InsertMetricParams{
		FlowRunID:   runID,
		StepID:      stepID,
		TaskID:      sql.NullInt64{Int64: taskID, Valid: taskID != 0},
		MetricName:  name,
		MetricValue: value,
	}))
}

func outcome(cause error) (status, message string) {
	if cause != nil {
		return StatusFailed, cause.Error()
	}

	return StatusCompleted, ""
}

func wrap(action string, err error) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("db: %s: %w", action, err)
}
