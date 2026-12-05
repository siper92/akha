package site

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

func restore(ctx context.Context, sp *service.FlowService, run db_sdk.FlowRun) (*BuildData, flow.StepID, error) {
	input, err := readSaved(ctx, sp.Cache(), flowInputFile)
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

		if err := restoreStep(ctx, sp, data, row); err != nil {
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

func restoreStep(ctx context.Context, sp *service.FlowService, data *BuildData, row db_sdk.FlowStep) error {
	text, err := readSaved(ctx, sp.Cache(), filepath.Base(row.OutputFilePath))
	if err != nil {
		return err
	}

	id := flow.StepID(row.StepID)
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
