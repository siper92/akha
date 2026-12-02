package site

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/cfg"
	"github.com/siper92/akha/projects/flow_gen/internal/debug"
	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/metrics"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

var (
	_ flow.FlowMachine[*service.FlowService] = (*BuildSiteFlow)(nil)
	_ flow.Observer                          = (*stepObserver)(nil)
)

type SiteCreateStep = flow.FlowStep[*service.FlowService, *BuildData]

const (
	runNamePrefix = "site_gen_"
	runNameFormat = "2006_01_02_15_04_05"
)

type Params struct {
	Config   *cfg.Config
	Store    db.Store
	AI       ai.Client
	Input    string
	FlowName string
}

type BuildSiteFlow struct {
	machine *flow.BasicFlow[*service.FlowService, *BuildData]
	sp      *service.FlowService
	run     db_sdk.FlowRun
}

func NewSiteBuildFlow(ctx context.Context, p Params) (*BuildSiteFlow, error) {
	if p.FlowName != "" {
		b, err := resume(ctx, p)
		switch {
		case err == nil:
			return b, nil
		case errors.Is(err, db.ErrNotFound):
			debug.Warn("flow %s was not found, a new flow is started", p.FlowName)
		case errors.Is(err, ErrFlowData):
			debug.Warn("flow %s can't be continued (%v), a new flow is started", p.FlowName, err)
		default:
			return nil, err
		}
	}

	return start(ctx, p)
}

func (b *BuildSiteFlow) Name() string { return b.run.Name }

func (b *BuildSiteFlow) Info() flow.RunInfo { return b.machine.Info() }

func (b *BuildSiteFlow) Run(ctx context.Context) flow.FlowResult {
	started := time.Now()
	result := b.machine.Run(ctx)

	saveCtx := context.WithoutCancel(ctx)
	saveErr := errors.Join(
		b.sp.Metrics().Flow(saveCtx, time.Since(started)),
		b.sp.DB().FinishRun(saveCtx, b.run.ID, result.Err),
	)

	if saveErr != nil {
		result.Err = errors.Join(result.Err, saveErr)
		if result.Status == flow.StatusCompleted {
			result.Status = flow.StatusFailed
		}
	}

	return result
}

func start(ctx context.Context, p Params) (*BuildSiteFlow, error) {
	if strings.TrimSpace(p.Input) == "" {
		return nil, ErrEmptyInput
	}

	run, err := p.Store.CreateRun(ctx, runNamePrefix+time.Now().Format(runNameFormat))
	if err != nil {
		return nil, err
	}

	cache, err := openCache(p.Config, run.Name)
	if err != nil {
		return nil, err
	}

	if err = cache.WriteFile(ctx, flowInputFile, p.Input); err != nil {
		return nil, err
	}

	return build(ctx, p, run, cache, NewBuildData(run.ID, p.Input), ClarifyStepID)
}

func resume(ctx context.Context, p Params) (*BuildSiteFlow, error) {
	run, err := p.Store.Run(ctx, p.FlowName)
	if err != nil {
		return nil, err
	}

	cache, err := openCache(p.Config, run.Name)
	if err != nil {
		return nil, err
	}

	data, startStep, err := restore(ctx, p.Store, run, cache)
	if err != nil {
		return nil, err
	}

	if err = p.Store.ReopenRun(ctx, run.ID); err != nil {
		return nil, err
	}

	return build(ctx, p, run, cache, data, startStep)
}

func restore(ctx context.Context, store db.Store, run db_sdk.FlowRun, cache vfs.FSService) (*BuildData, flow.StepID, error) {
	input, err := readSaved(ctx, cache, flowInputFile)
	if err != nil {
		return nil, "", err
	}

	rows, err := store.Steps(ctx, run.ID)
	if err != nil {
		return nil, "", err
	}

	completed := map[flow.StepID]db_sdk.FlowStep{}
	for _, row := range rows {
		if row.Status == db.StatusCompleted {
			completed[flow.StepID(row.StepID)] = row
		}
	}

	data := NewBuildData(run.ID, input)
	for _, id := range siteStepOrder {
		row, ok := completed[id]
		if !ok {
			return data, id, nil
		}

		text, err := readSaved(ctx, cache, filepath.Base(row.OutputFilePath))
		if err != nil {
			return nil, "", err
		}

		if err := restoreStep(ctx, store, data, id, text); err != nil {
			return nil, "", err
		}
	}

	return data, flow.FinalStepID, nil
}

func restoreStep(ctx context.Context, store db.Store, data *BuildData, id flow.StepID, text string) error {
	switch id {
	case ClarifyStepID:
		ClarifyKey.Set(data, text)
	case PlanStepID:
		PlanKey.Set(data, text)
	case ImplementStepID:
		ImplementKey.Set(data, text)
	case TasksStepID:
		plan, err := flow.ParseTaskPlan(text)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrFlowData, err)
		}
		stories, err := store.Stories(ctx, data.RunID)
		if err != nil {
			return err
		}
		if len(stories) == 0 {
			return fmt.Errorf("%w: no stories", ErrFlowData)
		}
		TasksKey.Set(data, plan)
		TasksRawKey.Set(data, text)
	}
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

func openCache(c *cfg.Config, runName string) (vfs.FSService, error) {
	return vfs.NewDisk(filepath.Join(c.CacheDir, runName))
}

func build(
	ctx context.Context,
	p Params,
	run db_sdk.FlowRun,
	cache vfs.FSService,
	data *BuildData,
	startStep flow.StepID,
) (*BuildSiteFlow, error) {
	output, err := vfs.NewDisk(filepath.Join(p.Config.OutputDir, run.Name))
	if err != nil {
		return nil, err
	}

	recorder, err := metrics.NewRecorder(ctx, run.ID, p.Store, cache)
	if err != nil {
		return nil, err
	}

	sp := service.NewFlowService(service.Params{
		AI:      p.AI,
		Output:  output,
		Cache:   cache,
		DB:      p.Store,
		Metrics: recorder,
	})

	machine := flow.NewBasicFlow(flow.NewFlowParams[*service.FlowService, *BuildData]{
		Name:      run.Name,
		RunID:     fmt.Sprint(run.ID),
		Steps:     []SiteCreateStep{NewClarifyStep(), NewPlanStep(), NewTaskStep(), NewImplementStep()},
		StartStep: startStep,
		StepGraph: siteFlowGraph,
		Services:  sp,
		Data:      data,
		Observer: &stepObserver{
			runID:    run.ID,
			cacheDir: filepath.Join(p.Config.CacheDir, run.Name),
			store:    p.Store,
			metrics:  recorder,
		},
	})

	return &BuildSiteFlow{machine: machine, sp: sp, run: run}, nil
}

type stepObserver struct {
	runID    int64
	cacheDir string
	store    db.Store
	metrics  metrics.Service
}

func (o *stepObserver) StepStarted(ctx context.Context, id flow.StepID) error {
	return o.store.StartStep(
		ctx,
		o.runID,
		string(id),
		filepath.Join(o.cacheDir, inputFile(id)),
		filepath.Join(o.cacheDir, outputFile(id)),
	)
}

func (o *stepObserver) StepFinished(ctx context.Context, record flow.StepRecord) error {
	cause := record.Err
	if cause == nil && record.Result.Outcome != flow.OutcomeOK {
		cause = fmt.Errorf("%w: outcome %s", flow.ErrStepFailed, record.Result.Outcome)
	}

	return errors.Join(
		o.store.FinishStep(ctx, o.runID, string(record.Step), cause),
		o.metrics.Step(ctx, string(record.Step), record.Duration),
	)
}
