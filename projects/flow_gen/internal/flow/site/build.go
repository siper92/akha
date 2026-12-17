package site

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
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

type ServicesFunc func(ctx context.Context, rc RunContext, run db_sdk.FlowRun) (*service.FlowService, error)

const (
	runNamePrefix = "site_gen_"
	runNameFormat = "2006_01_02_15_04_05"
)

var (
	ErrUnknownStep   = errors.New("unknown step")
	ErrStepNotReady  = errors.New("previous steps are not completed")
	ErrInvalidParams = errors.New("invalid site params")
)

type SiteBuildParams struct {
	OpenStore StoreFunc
	CacheDir  string
	StepDefs  fs.FS
	Input     string
	FlowName  string
	Step      flow.StepID
	Steps     []SiteCreateStep
	SiteGraph flow.StepGraph
	Services  ServicesFunc
}

func (p SiteBuildParams) Build() (BuildSiteFlow, error) {
	switch {
	case p.OpenStore == nil:
		return SiteBuildParams{}, fmt.Errorf("%w: store", ErrInvalidParams)
	case p.CacheDir == "":
		return SiteBuildParams{}, fmt.Errorf("%w: cache dir", ErrInvalidParams)
	case p.StepDefs == nil:
		return SiteBuildParams{}, fmt.Errorf("%w: step definitions", ErrInvalidParams)
	case p.Services == nil:
		return SiteBuildParams{}, fmt.Errorf("%w: services", ErrInvalidParams)
	case len(p.Steps) == 0:
		return SiteBuildParams{}, fmt.Errorf("%w: steps", ErrInvalidParams)
	case len(p.SiteGraph) == 0:
		return SiteBuildParams{}, fmt.Errorf("%w: flow graph", ErrInvalidParams)
	}

	return p, nil
}

type BuildSiteFlow struct {
	machine *flow.BasicFlow[*service.FlowService, *BuildData]
	sp      *service.FlowService
	rc      RunContext
	run     db_sdk.FlowRun
}

func NewSiteBuildFlow(ctx context.Context, p SiteBuildParams) (*BuildSiteFlow, error) {
	if p.Step != "" && stepIndex(p.Step) < 0 {
		return nil, fmt.Errorf("%w: %s", ErrUnknownStep, p.Step)
	}

	if p.FlowName != "" {
		if !runExists(p.CacheDir, p.FlowName) {
			utils.Warn("flow %s was not found, a new flow is started", p.FlowName)
			return start(ctx, p)
		}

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

func (b *BuildSiteFlow) RunContext() RunContext { return b.rc }

func (b *BuildSiteFlow) Close() error { return b.rc.Store.Close() }

func (b *BuildSiteFlow) Run(ctx context.Context) flow.FlowResult {
	utils.Info("flow: %s, step: %s", b.Name(), b.Info().CurrentStep())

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

func start(ctx context.Context, p SiteBuildParams) (_ *BuildSiteFlow, err error) {
	if strings.TrimSpace(p.Input) == "" {
		return nil, ErrEmptyInput
	}

	startStep, err := pickStep(ClarifyStepID, p.Step)
	if err != nil {
		return nil, err
	}

	rc, err := openRunContext(ctx, p, runNamePrefix+time.Now().Format(runNameFormat))
	if err != nil {
		return nil, err
	}
	defer rc.close(&err)

	run, err := rc.Store.CreateRun(ctx, rc.Name)
	if err != nil {
		return nil, err
	}

	if err := rc.setup(ctx, p.Input); err != nil {
		return nil, err
	}

	sp, err := p.Services(ctx, rc, run)
	if err != nil {
		return nil, err
	}
	utils.Debug("flow %s: new run %d in %s", run.Name, run.ID, rc.ExecPath())

	return newFlow(
		p,
		rc,
		run,
		sp,
		NewBuildData(run.ID, p.Input),
		startStep,
	), nil
}

func resume(ctx context.Context, p SiteBuildParams) (_ *BuildSiteFlow, err error) {
	rc, err := openRunContext(ctx, p, p.FlowName)
	if err != nil {
		return nil, err
	}
	defer rc.close(&err)

	run, err := rc.Store.Run(ctx, p.FlowName)
	if err != nil {
		return nil, err
	}

	sp, err := p.Services(ctx, rc, run)
	if err != nil {
		return nil, err
	}

	data, next, err := restore(ctx, sp, rc, run)
	if err != nil {
		return nil, err
	}

	startStep, err := pickStep(next, p.Step)
	if err != nil {
		return nil, err
	}

	if err := rc.Store.ReopenRun(ctx, run.ID); err != nil {
		return nil, err
	}
	utils.Debug("flow %s: run %d is continued from step %s in %s", run.Name, run.ID, startStep, rc.ExecPath())

	return newFlow(p, rc, run, sp, data, startStep), nil
}

func newFlow(p SiteBuildParams, rc RunContext, run db_sdk.FlowRun, sp *service.FlowService, data *BuildData, startStep flow.StepID) *BuildSiteFlow {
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
			runID:   run.ID,
			store:   sp.DB(),
			metrics: sp.Metrics(),
		},
	})

	return &BuildSiteFlow{machine: machine, sp: sp, rc: rc, run: run}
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
