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

type FileVersionInput struct {
	RunContextID int64
	Path         string
	Step         string
	Kind         string
	Key          string
	Meta         string
	Checksum     string
	Snapshot     string
}

type CallRow = db_sdk.InsertAICallParams

type RunContextStore interface {
	EnsureRunContext(ctx context.Context, name string, kind string) (db_sdk.RunContext, error)
	RunContext(ctx context.Context, name string) (db_sdk.RunContext, error)
}

type VersionStore interface {
	SaveFileVersion(ctx context.Context, in FileVersionInput) (db_sdk.FileVersion, error)
	LatestFileVersion(ctx context.Context, path string) (db_sdk.FileVersion, error)
	FileVersion(ctx context.Context, path string, version int64) (db_sdk.FileVersion, error)
	FileVersions(ctx context.Context, path string) ([]db_sdk.FileVersion, error)
	BindStepVersion(ctx context.Context, flowRunID int64, stepID string, role string, fileVersionID int64) error
	RecordCall(ctx context.Context, row CallRow) error
}

type Repository interface {
	Store
	RunContextStore
	VersionStore
	Queries() *db_sdk.Queries
}

type Store interface {
	CreateRun(ctx context.Context, name string) (db_sdk.FlowRun, error)
	Run(ctx context.Context, name string) (db_sdk.FlowRun, error)
	ReopenRun(ctx context.Context, runID int64) error
	FinishRun(ctx context.Context, runID int64, cause error) error

	StartStep(ctx context.Context, runID int64, stepID string) error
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
