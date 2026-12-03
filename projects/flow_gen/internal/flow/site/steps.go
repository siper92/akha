package site

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/debug"
	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/parse"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/metrics"
)

var _ SiteCreateStep = (*askStep)(nil)

type askStep struct {
	id     flow.StepID
	cnf    stepConfig
	def    func() (*parse.MDFlowStep, error)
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

	text, err := a.ask(ctx, s, prompt)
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
	def, err := a.def()
	if err != nil {
		return "", fmt.Errorf("%s definition: %w", a.id, err)
	}

	input, err := a.input.Get(d)
	if err != nil {
		return "", fmt.Errorf("%s input: %w", a.id, err)
	}

	return defText(def) + "\n\n# @input\n" + input, nil
}

func (a *askStep) ask(ctx context.Context, s *service.FlowService, prompt string) (string, error) {
	if err := s.Cache().WriteFile(ctx, inputFile(a.id), prompt); err != nil {
		return "", err
	}

	debug.Debug("step %s: ai call, input file: %s, output file: %s", a.id, inputFile(a.id), outputFile(a.id))
	resp, err := s.AI().Run(ctx, a.cnf.request(prompt))
	s.Metrics().AI(metrics.Scope{StepID: string(a.id)}, resp)

	saveErr := s.Cache().WriteFile(context.WithoutCancel(ctx), outputFile(a.id), resp.Text)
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
