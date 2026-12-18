package site

import (
	"errors"
	"fmt"
	"strings"

	"context"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/version"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

func restore(ctx context.Context, sp *service.FlowService, rc RunContext, run db_sdk.FlowRun) (*BuildData, flow.StepID, error) {
	input, err := readFlowInput(rc)
	if err != nil {
		return nil, "", err
	}

	completed, err := completedSteps(ctx, sp.DB(), run.ID)
	if err != nil {
		return nil, "", err
	}

	data := NewBuildData(run.ID, input)
	data.Layout = rc.Layout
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
	text, err := readLastOutput(sp, rc, id)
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

func readFlowInput(rc RunContext) (string, error) {
	if rc.Versions != nil {
		text, err := rc.Versions.Read(runctx.FlowInputFile, 0)
		return checkSaved(text, err, runctx.FlowInputFile)
	}

	text, err := rc.VirtualFS.ReadFile(runctx.FlowInputFile)
	return checkSaved(text, err, runctx.FlowInputFile)
}

func readLastOutput(sp *service.FlowService, rc RunContext, id flow.StepID) (string, error) {
	if v := sp.Versions(); v != nil {
		name := rc.Layout.StepOutput(string(id), outputExt(id))
		text, err := v.Read(name, 0)
		return checkSaved(text, err, name)
	}

	text, err := sp.Cache().ReadFile(outputFile(id))
	return checkSaved(text, err, outputFile(id))
}

func checkSaved(text string, err error, name string) (string, error) {
	if errors.Is(err, vfs.ErrNotFound) || errors.Is(err, version.ErrNotFound) {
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
