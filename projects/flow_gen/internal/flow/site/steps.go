package site

import (
	"context"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
)

var _ SiteCreateStep = (*askStep)(nil)

type askConfig struct {
	Model        ai.AIModelLevel
	SystemPrompt string
}

type askStep struct {
	StepID            flow.StepID
	cnf               askConfig
	requestBuilder    func(s *service.FlowService, d *BuildData) (ai.Request, error)
	responseHandler   func(s *service.FlowService, d *BuildData, response ai.Response) error
	responseValidator func(s *service.FlowService, d *BuildData, response ai.Response) error
}

func (a *askStep) ID() flow.StepID {
	return a.StepID
}

func (a *askStep) Execute(ctx context.Context, s *service.FlowService, d *BuildData) (flow.Result, error) {
	//TODO implement me
	panic("implement me")
}
