package site

import (
	"context"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
)

var _ flow.FlowMachine[*service.FlowService] = (*BuildSiteFlow)(nil)

type SiteCreateStep flow.FlowStep[*service.FlowService, *BuildData]

type BuildSiteFlow struct {
	steps map[flow.StepID]SiteCreateStep
	graph map[flow.StepID]map[flow.Outcome]flow.Transition
	sp    *service.FlowService
}

func (b BuildSiteFlow) Run(ctx context.Context) flow.FlowResult {
	//TODO implement me
	panic("implement me")
}

func (b BuildSiteFlow) Info() flow.RunInfo {
	//TODO implement me
	panic("implement me")
}

func (b BuildSiteFlow) Name() string {
	//TODO implement me
	panic("implement me")
}

func NewSiteBuildFlow() *BuildSiteFlow {
	return &BuildSiteFlow{
		sp:    service.NewFlowService(),
		graph: siteFlowGraph,
		steps: map[flow.StepID]SiteCreateStep{
			ClarifyStepID:   NewClarifyStep(),
			PlanStepID:      NewPlanStep(),
			TasksStepID:     NewTaskStep(),
			ImplementStepID: NewImplementStep(),
		},
	}
}
