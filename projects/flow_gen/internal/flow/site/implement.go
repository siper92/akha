package site

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/parse"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

var _ SiteCreateStep = (*implementStep)(nil)

type implementStep struct {
	cnf stepConfig
	def func() (*parse.MDFlowStep, error)
}

func (i *implementStep) ID() flow.StepID { return ImplementStepID }

func (i *implementStep) Execute(ctx context.Context, s *service.FlowService, d *BuildData) (flow.Result, error) {
	raw, err := TasksRawKey.Get(d)
	if err != nil {
		return flow.Result{}, err
	}
	if err := s.Cache().WriteFile(ctx, inputFile(ImplementStepID), raw); err != nil {
		return flow.Result{}, err
	}

	stories, err := s.DB().Stories(ctx, d.RunID)
	if err != nil {
		return flow.Result{}, err
	}
	if len(stories) == 0 {
		return flow.Result{}, flow.ErrNoTasks
	}

	utils.Debug("step %s: %d stories", ImplementStepID, len(stories))

	brief, err := i.brief(d)
	if err != nil {
		return flow.Result{}, err
	}

	steps, graph := i.storySteps(stories, brief)
	result := flow.NewBasicFlow(flow.NewFlowParams[*service.FlowService, *BuildData]{
		Name:      string(ImplementStepID),
		RunID:     fmt.Sprint(d.RunID),
		Steps:     steps,
		StartStep: steps[0].ID(),
		StepGraph: graph,
		Services:  s,
		Data:      d,
		Observer:  &storyObserver{metrics: s.Metrics()},
	}).Run(ctx)

	summary := summarize(result.History)
	ImplementKey.Set(d, summary)

	saveErr := s.Cache().WriteFile(context.WithoutCancel(ctx), outputFile(ImplementStepID), summary)
	if err := errors.Join(result.Err, saveErr); err != nil {
		return flow.Result{}, err
	}

	return flow.Result{Outcome: flow.OutcomeOK, Message: summary}, nil
}

func (i *implementStep) brief(d *BuildData) (string, error) {
	plan, err := PlanKey.Get(d)
	if err != nil {
		return "", fmt.Errorf("%s input: %w", ImplementStepID, err)
	}

	def, err := i.def()
	if err != nil {
		return "", fmt.Errorf("%s definition: %w", ImplementStepID, err)
	}

	return defText(def) + "\n\n# @plan\n" + plan, nil
}

func (i *implementStep) storySteps(stories []db_sdk.FlowStory, brief string) ([]SiteCreateStep, flow.StepGraph) {
	steps := make([]SiteCreateStep, 0, len(stories))
	graph := flow.StepGraph{}
	for n, story := range stories {
		next := flow.FinalStepID
		if n+1 < len(stories) {
			next = storyStepID(stories[n+1])
		}
		steps = append(steps, &storyStep{cnf: i.cnf, brief: brief, story: story})
		graph[storyStepID(story)] = map[flow.Outcome]flow.Transition{flow.OutcomeOK: {Next: next}}
	}
	return steps, graph
}

func summarize(history []flow.StepRecord) string {
	lines := make([]string, 0, len(history))
	for _, record := range history {
		lines = append(lines, fmt.Sprintf("%s: %s %s", record.Step, record.Result.Outcome, record.Result.Message))
	}
	return strings.Join(lines, "\n")
}
