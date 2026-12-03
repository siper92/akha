package site

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/cfg"
	"github.com/siper92/akha/projects/flow_gen/internal/debug"
	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
)

var _ flow.FlowMachine[*service.FlowService] = (*BuildSiteFlow)(nil)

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

	b, err := newBuilder(p, run)
	if err != nil {
		return nil, err
	}

	if err := b.cache.WriteFile(ctx, flowInputFile, p.Input); err != nil {
		return nil, err
	}

	b.data = NewBuildData(run.ID, p.Input)
	b.startStep = ClarifyStepID
	debug.Debug("flow %s: new run %d", run.Name, run.ID)

	return b.build(ctx)
}

func resume(ctx context.Context, p Params) (*BuildSiteFlow, error) {
	run, err := p.Store.Run(ctx, p.FlowName)
	if err != nil {
		return nil, err
	}

	b, err := newBuilder(p, run)
	if err != nil {
		return nil, err
	}

	if err := b.restore(ctx); err != nil {
		return nil, err
	}

	if err := p.Store.ReopenRun(ctx, run.ID); err != nil {
		return nil, err
	}
	debug.Debug("flow %s: run %d is continued from step %s", run.Name, run.ID, b.startStep)

	return b.build(ctx)
}
