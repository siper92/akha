package site

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/parse"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/metrics"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

var _ SiteCreateStep = (*askStep)(nil)

type askStep struct {
	id     flow.StepID
	cnf    StepConfig
	def    *parse.MDFlowStep
	input  flow.Key[string]
	output flow.Key[string]
	handle func(ctx context.Context, s *service.FlowService, d *BuildData, text string) error
}

func (a *askStep) ID() flow.StepID { return a.id }

func (a *askStep) Execute(ctx context.Context, s *service.FlowService, d *BuildData) (flow.Result, error) {
	prompt, err := a.prompt(d)
	if err != nil {
		return flow.Result{}, err
	}

	text, err := a.ask(ctx, s, d, prompt)
	if err != nil {
		return flow.Result{}, err
	}

	if a.handle != nil {
		if err := a.handle(ctx, s, d, text); err != nil {
			return flow.Result{}, fmt.Errorf("%w: %s: %w", ErrAsk, a.id, err)
		}
	}
	a.output.Set(d, text)

	return flow.Result{Outcome: flow.OutcomeOK}, nil
}

func (a *askStep) prompt(d *BuildData) (string, error) {
	input, err := a.input.Get(d)
	if err != nil {
		return "", fmt.Errorf("%s input: %w", a.id, err)
	}

	text := defText(a.def) + "\n\n# @input\n" + input
	if a.cnf.MaxStories > 0 || a.cnf.MaxTasks > 0 {
		text += fmt.Sprintf("\n\n# @limits\nmax stories: %d\nmax tasks per story: %d", a.cnf.MaxStories, a.cnf.MaxTasks)
	}

	return text, nil
}

func (a *askStep) ask(ctx context.Context, s *service.FlowService, d *BuildData, prompt string) (string, error) {
	if err := saveStepInput(s, d, a.id, prompt); err != nil {
		return "", err
	}

	utils.Debug("step %s: ai call, input file: %s, output file: %s", a.id, inputFile(a.id), outputFile(a.id))
	resp, err := s.AI().Run(ai.WithCallScope(ctx, ai.CallScope{StepID: string(a.id)}), a.cnf.request(prompt))
	s.Metrics().AI(metrics.Scope{StepID: string(a.id)}, resp)

	saveErr := saveStepOutput(s, d, a.id, resp.Text)
	if err != nil {
		return "", errors.Join(fmt.Errorf("%w: %s: %w", ErrAsk, a.id, err), saveErr)
	}
	if saveErr != nil {
		return "", saveErr
	}

	if strings.TrimSpace(resp.Text) == "" {
		return "", fmt.Errorf("%w: %s", ErrEmptyAnswer, a.id)
	}

	return resp.Text, nil
}
