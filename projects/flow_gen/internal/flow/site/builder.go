package site

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

func restore(ctx context.Context, sp *service.FlowService, rc RunContext, run db_sdk.FlowRun) (*BuildData, flow.StepID, error) {
	input, err := readSaved(ctx, rc.Files, flowInputPath)
	if err != nil {
		return nil, "", err
	}

	completed, err := completedSteps(ctx, sp.DB(), run.ID)
	if err != nil {
		return nil, "", err
	}

	data := NewBuildData(run.ID, input)
	for _, id := range siteStepOrder {
		row, ok := completed[id]
		if !ok {
			return data, id, nil
		}

		if err := restoreStep(ctx, sp, rc, data, row); err != nil {
			return nil, "", err
		}
	}

	return data, flow.FinalStepID, nil
}

func completedSteps(ctx context.Context, store db.Store, runID int64) (map[flow.StepID]db_sdk.FlowStep, error) {
	rows, err := store.Steps(ctx, runID)
	if err != nil {
		return nil, err
	}

	completed := map[flow.StepID]db_sdk.FlowStep{}
	for _, row := range rows {
		if row.Status == db.StatusCompleted {
			completed[flow.StepID(row.StepID)] = row
		}
	}
	return completed, nil
}

func restoreStep(ctx context.Context, sp *service.FlowService, rc RunContext, data *BuildData, row db_sdk.FlowStep) error {
	id := flow.StepID(row.StepID)
	text, err := readLastOutput(ctx, rc, id)
	if err != nil {
		return err
	}

	if id == TasksStepID {
		if err := restoreTaskPlan(ctx, sp, data, text); err != nil {
			return err
		}
	}

	stepOutputs[id].Set(data, text)
	return nil
}

func restoreTaskPlan(ctx context.Context, sp *service.FlowService, data *BuildData, text string) error {
	plan, err := flow.ParseTaskPlan(text)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrFlowData, err)
	}

	stories, err := sp.DB().Stories(ctx, data.RunID)
	if err != nil {
		return err
	}
	if len(stories) == 0 {
		return fmt.Errorf("%w: no stories", ErrFlowData)
	}

	TasksKey.Set(data, plan)
	return nil
}

// readLastOutput reads the step output from the newest execution folder that has it.
func readLastOutput(ctx context.Context, rc RunContext, id flow.StepID) (string, error) {
	entries, err := rc.Files.ReadDir(ctx, RunExecDir)
	if err != nil {
		return "", err
	}

	// the execution folders are timestamps, the newest is the last by name
	dirs := []string{}
	for _, entry := range entries {
		if entry.Dir {
			dirs = append(dirs, entry.Name)
		}
	}
	slices.Sort(dirs)
	slices.Reverse(dirs)

	for _, dir := range dirs {
		text, err := readSaved(ctx, rc.Files, path.Join(RunExecDir, dir, outputFile(id)))
		if errors.Is(err, ErrFlowData) {
			continue
		}
		return text, err
	}

	return "", fmt.Errorf("%w: %s", ErrFlowData, outputFile(id))
}

func readSaved(ctx context.Context, cache vfs.FSService, name string) (string, error) {
	text, err := cache.ReadFile(ctx, name)
	if errors.Is(err, vfs.ErrNotFound) {
		return "", fmt.Errorf("%w: %s", ErrFlowData, name)
	}
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("%w: %s is empty", ErrFlowData, name)
	}
	return text, nil
}
