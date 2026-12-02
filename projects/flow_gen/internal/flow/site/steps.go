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
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/metrics"
)

var _ SiteCreateStep = (*askStep)(nil)

type askConfig struct {
	Model        ai.AIModelLevel
	SystemPrompt string
	Format       map[string]any
}

type askStep struct {
	id     flow.StepID
	cnf    askConfig
	def    func() (*parse.MDFlowStep, error)
	input  flow.Key[string]
	handle func(ctx context.Context, s *service.FlowService, d *BuildData, text string) error
}

func (a *askStep) ID() flow.StepID { return a.id }

func (a *askStep) Execute(ctx context.Context, s *service.FlowService, d *BuildData) (flow.Result, error) {
	prompt, err := a.prompt(d)
	if err != nil {
		return flow.Result{}, err
	}
	if err := s.Cache().WriteFile(ctx, inputFile(a.id), prompt); err != nil {
		return flow.Result{}, err
	}

	resp, err := s.AI().Run(ctx, ai.Request{
		System: a.cnf.SystemPrompt,
		Prompt: prompt,
		Model:  a.cnf.Model,
		Format: a.cnf.Format,
	})
	s.Metrics().AI(metrics.Scope{StepID: string(a.id)}, resp)

	saveErr := s.Cache().WriteFile(context.WithoutCancel(ctx), outputFile(a.id), resp.Text)
	if err != nil {
		return flow.Result{}, errors.Join(fmt.Errorf("%w: %s: %w", ErrAsk, a.id, err), saveErr)
	}
	if saveErr != nil {
		return flow.Result{}, saveErr
	}
	if strings.TrimSpace(resp.Text) == "" {
		return flow.Result{}, fmt.Errorf("%w: %s", ErrEmptyAnswer, a.id)
	}

	if err := a.handle(ctx, s, d, resp.Text); err != nil {
		return flow.Result{}, fmt.Errorf("%w: %s: %w", ErrAsk, a.id, err)
	}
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

func toStories(plan flow.TaskPlan) []db.Story {
	stories := make([]db.Story, 0, len(plan.Stories))
	for _, story := range plan.Stories {
		tasks := make([]db.Task, 0, len(story.Tasks))
		for _, task := range story.Tasks {
			tasks = append(tasks, db.Task{Name: task.TaskName, Definition: task.TaskDefinition})
		}
		stories = append(stories, db.Story{
			Name:       story.StoryName,
			Definition: story.StoryDefinition,
			Aim:        story.StoryAim,
			Tasks:      tasks,
		})
	}
	return stories
}
