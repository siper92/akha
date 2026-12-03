package db

import (
	"context"
	"errors"

	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
)

const (
	StatusPending   = "pending"
	StatusRunning   = "running"
	StatusCompleted = "completed"
	StatusFailed    = "failed"
)

var ErrNotFound = errors.New("db: not found")

type Story struct {
	Name       string
	Definition string
	Aim        string
	Tasks      []Task
}

type Task struct {
	Name       string
	Definition string
}

type Metric struct {
	RunID  int64
	StepID string
	TaskID int64
	Name   string
	Value  float64
}

type Store interface {
	CreateRun(ctx context.Context, name string) (db_sdk.FlowRun, error)
	Run(ctx context.Context, name string) (db_sdk.FlowRun, error)
	ReopenRun(ctx context.Context, runID int64) error
	FinishRun(ctx context.Context, runID int64, cause error) error

	StartStep(ctx context.Context, runID int64, stepID, inputPath, outputPath string) error
	FinishStep(ctx context.Context, runID int64, stepID string, cause error) error
	Steps(ctx context.Context, runID int64) ([]db_sdk.FlowStep, error)

	ReplaceStories(ctx context.Context, runID int64, stories []Story) error
	Stories(ctx context.Context, runID int64) ([]db_sdk.FlowStory, error)
	Tasks(ctx context.Context, storyID int64) ([]db_sdk.FlowTask, error)
	StartTask(ctx context.Context, taskID int64) error
	FinishTask(ctx context.Context, taskID int64, cause error) error

	AddMetric(ctx context.Context, metric Metric) error
	Close() error
}
