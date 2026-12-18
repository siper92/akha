package site

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/api"
	"github.com/siper92/akha/projects/flow_gen/internal/service/cache"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/knowledge"
	"github.com/siper92/akha/projects/flow_gen/internal/service/metrics"
	"github.com/siper92/akha/projects/flow_gen/internal/service/sourcemap"
	"github.com/siper92/akha/projects/flow_gen/internal/service/version"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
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

	RunContext          *flow.RunContext
	Cache               cache.Cache
	Store               db.Repository
	VersionService      version.Service
	APIProvider         api.Provider
	SourceMapService    sourcemap.Service
	RunKnowledgeService knowledge.Service
	FlowSteps           []SiteCreateStep
	Config              *utils.Config
}

func (p SiteBuildParams) Build() (*BuildSiteFlow, error) {
	ctx := context.Background()
	if p.RunContext != nil {
		return buildWithContext(ctx, p)
	}

	switch {
	case p.OpenStore == nil:
		return nil, fmt.Errorf("%w: store", ErrInvalidParams)
	case p.CacheDir == "":
		return nil, fmt.Errorf("%w: cache dir", ErrInvalidParams)
	case p.StepDefs == nil:
		return nil, fmt.Errorf("%w: step definitions", ErrInvalidParams)
	case p.Services == nil:
		return nil, fmt.Errorf("%w: services", ErrInvalidParams)
	case len(p.Steps) == 0:
		return nil, fmt.Errorf("%w: steps", ErrInvalidParams)
	case len(p.SiteGraph) == 0:
		return nil, fmt.Errorf("%w: flow graph", ErrInvalidParams)
	}

	return NewSiteBuildFlow(ctx, p)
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

func (b *BuildSiteFlow) Close() error { return b.rc.Close() }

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

	rc, err := openRunContext(ctx, p, runNamePrefix+time.Now().Format(runNameFormat), p.Input)
	if err != nil {
		return nil, err
	}
	defer closeOnError(&rc, &err)

	run, err := rc.Store.CreateRun(ctx, rc.FlowID)
	if err != nil {
		return nil, err
	}

	sp, err := p.Services(ctx, rc, run)
	if err != nil {
		return nil, err
	}
	utils.Debug("flow %s: new run %d in %s", run.Name, run.ID, rc.ExecDir)

	data := NewBuildData(run.ID, p.Input)
	data.Layout = rc.Layout

	return newFlow(p, rc, run, sp, data, startStep), nil
}

func resume(ctx context.Context, p SiteBuildParams) (_ *BuildSiteFlow, err error) {
	rc, err := openRunContext(ctx, p, p.FlowName, "")
	if err != nil {
		return nil, err
	}
	defer closeOnError(&rc, &err)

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
	utils.Debug("flow %s: run %d is continued from step %s in %s", run.Name, run.ID, startStep, rc.ExecDir)

	return newFlow(p, rc, run, sp, data, startStep), nil
}

func buildWithContext(ctx context.Context, p SiteBuildParams) (_ *BuildSiteFlow, err error) {
	rc := p.RunContext
	if len(p.FlowSteps) > 0 {
		p.Steps = p.FlowSteps
	}

	switch {
	case rc.Store == nil:
		return nil, fmt.Errorf("%w: run context store", ErrInvalidParams)
	case p.APIProvider == nil:
		return nil, fmt.Errorf("%w: api provider", ErrInvalidParams)
	case len(p.Steps) == 0:
		return nil, fmt.Errorf("%w: steps", ErrInvalidParams)
	case len(p.SiteGraph) == 0:
		return nil, fmt.Errorf("%w: flow graph", ErrInvalidParams)
	}

	if p.Step == "" {
		p.Step = rc.StartStep
	}

	if p.Step != "" && stepIndex(p.Step) < 0 {
		return nil, fmt.Errorf("%w: %s", ErrUnknownStep, p.Step)
	}

	run, resumed, err := openRun(ctx, rc)
	if err != nil {
		return nil, err
	}

	sp, err := newServices(ctx, p, run)
	if err != nil {
		return nil, err
	}

	data, next, err := initialData(ctx, sp, rc, run, resumed)
	if err != nil {
		return nil, err
	}

	startStep, err := pickStep(next, p.Step)
	if err != nil {
		return nil, err
	}

	if resumed {
		if err := rc.Store.ReopenRun(ctx, run.ID); err != nil {
			return nil, err
		}
	}
	utils.Debug("flow %s: run %d in %s", run.Name, run.ID, rc.RootDir)

	return newFlow(p, *rc, run, sp, data, startStep), nil
}

func openRun(ctx context.Context, rc *flow.RunContext) (db_sdk.FlowRun, bool, error) {
	run, err := rc.Store.Run(ctx, rc.FlowID)
	switch {
	case err == nil:
		return run, true, nil
	case errors.Is(err, db.ErrNotFound):
		run, err = rc.Store.CreateRun(ctx, rc.FlowID)
		return run, false, err
	default:
		return db_sdk.FlowRun{}, false, err
	}
}

func initialData(ctx context.Context, sp *service.FlowService, rc *flow.RunContext, run db_sdk.FlowRun, resumed bool) (*BuildData, flow.StepID, error) {
	if resumed {
		return restore(ctx, sp, *rc, run)
	}

	if strings.TrimSpace(rc.TaskInput) == "" {
		return nil, "", ErrEmptyInput
	}

	data := NewBuildData(run.ID, rc.TaskInput)
	data.Layout = rc.Layout

	return data, ClarifyStepID, nil
}

func newServices(ctx context.Context, p SiteBuildParams, run db_sdk.FlowRun) (*service.FlowService, error) {
	rc := p.RunContext
	cfg := p.Config
	if cfg == nil {
		cfg = utils.Get()
	}

	repo := p.Store
	if repo == nil {
		repo = rc.Repo
	}

	versions := p.VersionService
	if versions == nil {
		versions = rc.Versions
	}

	output, err := openOutput(cfg, rc.FlowID)
	if err != nil {
		return nil, err
	}

	recorder, err := metrics.NewRecorder(ctx, run.ID, rc.Store, rc.VirtualFS)
	if err != nil {
		return nil, err
	}

	client := p.APIProvider.Recorded(knowledge.NewCallRecorder(knowledge.RecorderParams{
		Root:      rc.VirtualFS,
		Repo:      repo,
		Layout:    rc.Layout,
		FlowRunID: run.ID,
	})).AI()

	params := service.Params{
		AI:        client,
		Output:    output,
		DB:        rc.Store,
		Metrics:   recorder,
		Versions:  versions,
		Knowledge: p.RunKnowledgeService,
		SourceMap: p.SourceMapService,
	}
	if p.Cache != nil {
		params.Cache = p.Cache.FS()
	}

	return service.NewFlowService(params), nil
}

func openOutput(cfg *utils.Config, flowID string) (vfs.FSService, error) {
	dir := filepath.Join(cfg.OutputDir, flowID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("output: create %s: %w", dir, err)
	}

	return vfs.NewDisk(dir)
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
