package site

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"strings"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"

	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
)

var _ flow.FlowMachine[*service.FlowService] = (*BuildSiteFlow)(nil)

type SiteCreateStep = flow.FlowStep[*service.FlowService, *BuildData]

type ServicesFunc func(ctx context.Context, run db_sdk.FlowRun) (*service.FlowService, error)

const (
	runNamePrefix = "site_gen_"
	runNameFormat = "2006_01_02_15_04_05"
)

var (
	ErrUnknownStep  = errors.New("unknown step")
	ErrStepNotReady = errors.New("previous steps are not completed")
)

type Params struct {
	Store     db.Store
	CacheDir  string
	Input     string
	FlowName  string
	Step      flow.StepID
	Steps     []SiteCreateStep
	SiteGraph flow.StepGraph
	Services  ServicesFunc
}

type BuildSiteFlow struct {
	machine *flow.BasicFlow[*service.FlowService, *BuildData]
	sp      *service.FlowService
	run     db_sdk.FlowRun
}

func NewSiteBuildFlow(ctx context.Context, p Params) (*BuildSiteFlow, error) {
	if p.Step != "" && stepIndex(p.Step) < 0 {
		return nil, fmt.Errorf("%w: %s", ErrUnknownStep, p.Step)
	}

	if p.FlowName != "" {
		b, err := resume(ctx, p)
		switch {
		case err == nil:
			return b, nil
		case errors.Is(err, db.ErrNotFound):
			utils.Warn("flow %s was not found, a new flow is started", p.FlowName)
		case errors.Is(err, ErrFlowData):
			utils.Warn("flow %s can't be continued (%v), a new flow is started", p.FlowName, err)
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

	startStep, err := pickStep(ClarifyStepID, p.Step)
	if err != nil {
		return nil, err
	}

	run, err := p.Store.CreateRun(ctx, runNamePrefix+time.Now().Format(runNameFormat))
	if err != nil {
		return nil, err
	}

	sp, err := p.Services(ctx, run)
	if err != nil {
		return nil, err
	}

	if err := sp.Cache().WriteFile(ctx, flowInputFile, p.Input); err != nil {
		return nil, err
	}
	utils.Debug("flow %s: new run %d", run.Name, run.ID)

	return newFlow(p, run, sp, NewBuildData(run.ID, p.Input), startStep), nil
}

func resume(ctx context.Context, p Params) (*BuildSiteFlow, error) {
	run, err := p.Store.Run(ctx, p.FlowName)
	if err != nil {
		return nil, err
	}

	sp, err := p.Services(ctx, run)
	if err != nil {
		return nil, err
	}

	data, next, err := restore(ctx, sp, run)
	if err != nil {
		return nil, err
	}

	startStep, err := pickStep(next, p.Step)
	if err != nil {
		return nil, err
	}

	if err := p.Store.ReopenRun(ctx, run.ID); err != nil {
		return nil, err
	}
	utils.Debug("flow %s: run %d is continued from step %s", run.Name, run.ID, startStep)

	return newFlow(p, run, sp, data, startStep), nil
}

func newFlow(p Params, run db_sdk.FlowRun, sp *service.FlowService, data *BuildData, startStep flow.StepID) *BuildSiteFlow {
	if p.Step != "" {
		p.SiteGraph = stopAfter(p.SiteGraph, p.Step)
	}

	machine := flow.NewBasicFlow(flow.NewFlowParams[*service.FlowService, *BuildData]{
		Name:      run.Name,
		RunID:     fmt.Sprint(run.ID),
		Steps:     p.Steps,
		StartStep: startStep,
		StepGraph: p.SiteGraph,
		Services:  sp,
		Data:      data,
		Observer: &stepObserver{
			runID:    run.ID,
			cacheDir: filepath.Join(p.CacheDir, run.Name),
			store:    sp.DB(),
			metrics:  sp.Metrics(),
		},
	})

	return &BuildSiteFlow{machine: machine, sp: sp, run: run}
}

func pickStep(next flow.StepID, want flow.StepID) (flow.StepID, error) {
	if want == "" {
		return next, nil
	}

	ready := stepIndex(next)
	if next == flow.FinalStepID {
		ready = len(siteStepOrder)
	}

	if stepIndex(want) > ready {
		return "", fmt.Errorf("%w: %s", ErrStepNotReady, want)
	}

	return want, nil
}

func stepIndex(id flow.StepID) int {
	for i, step := range siteStepOrder {
		if step == id {
			return i
		}
	}

	return -1
}

func stopAfter(graph flow.StepGraph, id flow.StepID) flow.StepGraph {
	last := make(map[flow.Outcome]flow.Transition, len(graph[id]))
	for outcome := range graph[id] {
		last[outcome] = flow.Transition{Next: flow.FinalStepID}
	}

	out := maps.Clone(graph)
	out[id] = last

	return out
}
