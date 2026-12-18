package site

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"path"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
)

const sampleDir = "sample"

//go:embed sample
var sampleFiles embed.FS

var sampleSteps = []flow.StepID{ClarifyStepID, PlanStepID, TasksStepID}

type SeedResult struct {
	Steps   []flow.StepID
	Skipped bool
}

func Seed(ctx context.Context, rc *flow.RunContext, sample bool) (SeedResult, error) {
	if err := rc.Versions.Reconcile(); err != nil {
		return SeedResult{}, fmt.Errorf("seed: %w", err)
	}

	run, _, err := openRun(ctx, rc)
	if err != nil {
		return SeedResult{}, fmt.Errorf("seed: open run: %w", err)
	}

	saved, err := rc.Store.Steps(ctx, run.ID)
	if err != nil {
		return SeedResult{}, fmt.Errorf("seed: read steps: %w", err)
	}

	if len(saved) > 0 {
		return SeedResult{Skipped: true}, nil
	}

	s := service.NewFlowService(service.Params{DB: rc.Store, Versions: rc.Versions})
	d := NewBuildData(run.ID, rc.TaskInput)
	d.Layout = rc.Layout

	if sample {
		if err := saveSample(s, d, rc.TaskInput); err != nil {
			return SeedResult{}, err
		}
	}

	steps, err := seedSteps(ctx, s, rc, d)
	if err != nil {
		return SeedResult{}, err
	}

	if len(steps) == 0 {
		return SeedResult{}, nil
	}

	if err := rc.Store.FinishRun(ctx, run.ID, nil); err != nil {
		return SeedResult{}, fmt.Errorf("seed: finish run: %w", err)
	}

	return SeedResult{Steps: steps}, nil
}

func saveSample(s *service.FlowService, d *BuildData, input string) error {
	for _, id := range sampleSteps {
		output, err := sampleFiles.ReadFile(path.Join(sampleDir, string(id)+outputExt(id)))
		if err != nil {
			return fmt.Errorf("seed: sample %s: %w", id, err)
		}

		if err := saveStepInput(s, d, id, input); err != nil {
			return fmt.Errorf("seed: save %s input: %w", id, err)
		}

		if err := saveStepOutput(s, d, id, string(output)); err != nil {
			return fmt.Errorf("seed: save %s output: %w", id, err)
		}

		input = string(output)
	}

	return nil
}

func seedSteps(ctx context.Context, s *service.FlowService, rc *flow.RunContext, d *BuildData) ([]flow.StepID, error) {
	var steps []flow.StepID
	for _, id := range siteStepOrder {
		text, err := readLastOutput(s, *rc, id)
		if errors.Is(err, ErrFlowData) {
			return steps, nil
		}

		if err != nil {
			return nil, fmt.Errorf("seed: read %s: %w", id, err)
		}

		if id == TasksStepID {
			if err := saveTaskPlan(ctx, s, d, text); err != nil {
				return nil, fmt.Errorf("seed: save task plan: %w", err)
			}
		}

		if err := rc.Store.StartStep(ctx, d.RunID, string(id)); err != nil {
			return nil, fmt.Errorf("seed: start %s: %w", id, err)
		}

		if err := rc.Store.FinishStep(ctx, d.RunID, string(id), nil); err != nil {
			return nil, fmt.Errorf("seed: finish %s: %w", id, err)
		}

		steps = append(steps, id)
	}

	return steps, nil
}
