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
	"github.com/siper92/akha/projects/flow_gen/internal/service/metrics"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

type builder struct {
	params    Params
	run       db_sdk.FlowRun
	cacheDir  string
	cache     vfs.FSService
	data      *BuildData
	startStep flow.StepID
}

func newBuilder(p Params, run db_sdk.FlowRun) (*builder, error) {
	cacheDir := filepath.Join(p.Config.CacheDir, run.Name)
	cache, err := vfs.NewDisk(cacheDir)
	if err != nil {
		return nil, err
	}

	return &builder{params: p, run: run, cacheDir: cacheDir, cache: cache}, nil
}

func (b *builder) build(ctx context.Context) (*BuildSiteFlow, error) {
	output, err := vfs.NewDisk(filepath.Join(b.params.Config.OutputDir, b.run.Name))
	if err != nil {
		return nil, err
	}

	recorder, err := metrics.NewRecorder(ctx, b.run.ID, b.params.Store, b.cache)
	if err != nil {
		return nil, err
	}

	sp := service.NewFlowService(service.Params{
		AI:      b.params.AI,
		Output:  output,
		Cache:   b.cache,
		DB:      b.params.Store,
		Metrics: recorder,
	})

	machine := flow.NewBasicFlow(flow.NewFlowParams[*service.FlowService, *BuildData]{
		Name:      b.run.Name,
		RunID:     fmt.Sprint(b.run.ID),
		Steps:     []SiteCreateStep{NewClarifyStep(), NewPlanStep(), NewTaskStep(), NewImplementStep()},
		StartStep: b.startStep,
		StepGraph: siteFlowGraph,
		Services:  sp,
		Data:      b.data,
		Observer: &stepObserver{
			runID:    b.run.ID,
			cacheDir: b.cacheDir,
			store:    b.params.Store,
			metrics:  recorder,
		},
	})

	return &BuildSiteFlow{machine: machine, sp: sp, run: b.run}, nil
}

func (b *builder) restore(ctx context.Context) error {
	input, err := b.readSaved(ctx, flowInputFile)
	if err != nil {
		return err
	}

	completed, err := b.completedSteps(ctx)
	if err != nil {
		return err
	}

	b.data = NewBuildData(b.run.ID, input)
	b.startStep = flow.FinalStepID
	for _, id := range siteStepOrder {
		row, ok := completed[id]
		if !ok {
			b.startStep = id
			return nil
		}

		if err := b.restoreStep(ctx, row); err != nil {
			return err
		}
	}

	return nil
}

func (b *builder) completedSteps(ctx context.Context) (map[flow.StepID]db_sdk.FlowStep, error) {
	rows, err := b.params.Store.Steps(ctx, b.run.ID)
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

func (b *builder) restoreStep(ctx context.Context, row db_sdk.FlowStep) error {
	text, err := b.readSaved(ctx, filepath.Base(row.OutputFilePath))
	if err != nil {
		return err
	}

	id := flow.StepID(row.StepID)
	if id == TasksStepID {
		if err := b.restoreTaskPlan(ctx, text); err != nil {
			return err
		}
	}

	stepOutputs[id].Set(b.data, text)
	return nil
}

func (b *builder) restoreTaskPlan(ctx context.Context, text string) error {
	plan, err := flow.ParseTaskPlan(text)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrFlowData, err)
	}

	stories, err := b.params.Store.Stories(ctx, b.run.ID)
	if err != nil {
		return err
	}
	if len(stories) == 0 {
		return fmt.Errorf("%w: no stories", ErrFlowData)
	}

	TasksKey.Set(b.data, plan)
	return nil
}

func (b *builder) readSaved(ctx context.Context, name string) (string, error) {
	text, err := b.cache.ReadFile(ctx, name)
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
