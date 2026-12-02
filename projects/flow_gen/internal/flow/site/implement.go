package site

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai/tools"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/metrics"
)

var (
	_ SiteCreateStep                     = (*implementStep)(nil)
	_ SiteCreateStep                     = (*storyStep)(nil)
	_ flow.FlowTask[string, ai.Response] = (flow.FlowTaskFunc[string, ai.Response])(nil)
	_ flow.Observer                      = (*storyObserver)(nil)
)

const implementSystemPrompt = "You implement a website task by task. " +
	"The only way to create or change files is with the provided tools."

type implementStep struct{}

func NewImplementStep() SiteCreateStep { return &implementStep{} }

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

	result := newImplementFlow(s, d, stories).Run(ctx)

	lines := []string{}
	for _, record := range result.History {
		lines = append(lines, fmt.Sprintf("%s: %s %s", record.Step, record.Result.Outcome, record.Result.Message))
	}
	summary := strings.Join(lines, "\n")
	ImplementKey.Set(d, summary)
	saveErr := s.Cache().WriteFile(context.WithoutCancel(ctx), outputFile(ImplementStepID), summary)
	if err := errors.Join(result.Err, saveErr); err != nil {
		return flow.Result{}, err
	}
	return flow.Result{Outcome: flow.OutcomeOK, Message: summary}, nil
}

func newImplementFlow(s *service.FlowService, d *BuildData, stories []db_sdk.FlowStory) flow.FlowMachine[*service.FlowService] {
	steps := make([]SiteCreateStep, 0, len(stories))
	graph := flow.StepGraph{}
	for i, story := range stories {
		next := flow.FinalStepID
		if i+1 < len(stories) {
			next = storyStepID(stories[i+1])
		}
		steps = append(steps, &storyStep{story: story})
		graph[storyStepID(story)] = map[flow.Outcome]flow.Transition{flow.OutcomeOK: {Next: next}}
	}

	return flow.NewBasicFlow(flow.NewFlowParams[*service.FlowService, *BuildData]{
		Name:      string(ImplementStepID),
		RunID:     fmt.Sprint(d.RunID),
		Steps:     steps,
		StartStep: storyStepID(stories[0]),
		StepGraph: graph,
		Services:  s,
		Data:      d,
		Observer:  &storyObserver{metrics: s.Metrics()},
	})
}

func storyStepID(story db_sdk.FlowStory) flow.StepID {
	return flow.StepID(fmt.Sprintf("story_%d", story.Position))
}

type storyObserver struct {
	metrics metrics.Service
}

func (o *storyObserver) StepStarted(context.Context, flow.StepID) error { return nil }

func (o *storyObserver) StepFinished(ctx context.Context, record flow.StepRecord) error {
	return o.metrics.Step(ctx, string(record.Step), record.Duration)
}

type storyStep struct {
	story db_sdk.FlowStory
}

func (st *storyStep) ID() flow.StepID { return storyStepID(st.story) }

func (st *storyStep) Execute(ctx context.Context, s *service.FlowService, d *BuildData) (flow.Result, error) {
	plan, err := PlanKey.Get(d)
	if err != nil {
		return flow.Result{}, err
	}
	def, err := GetImplementDef()
	if err != nil {
		return flow.Result{}, err
	}
	tasks, err := s.DB().Tasks(ctx, st.story.ID)
	if err != nil {
		return flow.Result{}, err
	}

	done := 0
	for _, task := range tasks {
		if task.TaskStatus != db.StatusCompleted {
			prompt := taskPrompt(defText(def), plan, st.story, task)
			if err := st.run(ctx, s, task, prompt); err != nil {
				return flow.Result{}, fmt.Errorf("task %s: %w", task.TaskName, err)
			}
		}
		done++
	}
	return flow.Result{
		Outcome: flow.OutcomeOK,
		Message: fmt.Sprintf("%s, %d tasks", st.story.StoryName, done),
	}, nil
}

func (st *storyStep) run(ctx context.Context, s *service.FlowService, task db_sdk.FlowTask, prompt string) error {
	name := fmt.Sprintf("%s/%s_task_%d", ImplementStepID, st.ID(), task.Position)
	saveCtx := context.WithoutCancel(ctx)

	if err := s.DB().StartTask(ctx, task.ID); err != nil {
		return err
	}
	if err := s.Cache().WriteFile(ctx, name+"_input", prompt); err != nil {
		return errors.Join(err, s.DB().FinishTask(saveCtx, task.ID, err))
	}

	started := time.Now()
	resp, err := newImplementTask(s.AI(), tools.Files(s.Output())).Process(ctx, prompt)
	duration := time.Since(started)

	err = errors.Join(
		err,
		s.Cache().WriteFile(saveCtx, name+"_output", resp.Text),
		s.Metrics().Task(saveCtx, metrics.Scope{
			StepID:   string(st.ID()),
			ParentID: string(ImplementStepID),
			TaskID:   task.ID,
		}, resp, duration),
	)
	return errors.Join(err, s.DB().FinishTask(saveCtx, task.ID, err))
}

func newImplementTask(client ai.Client, fileTools []ai.Tool) flow.FlowTask[string, ai.Response] {
	return flow.FlowTaskFunc[string, ai.Response](func(ctx context.Context, prompt string) (ai.Response, error) {
		return client.Run(ctx, ai.Request{
			System: implementSystemPrompt,
			Prompt: prompt,
			Model:  ai.AIModelLevelExpert,
			Tools:  fileTools,
		})
	})
}

func taskPrompt(def, plan string, story db_sdk.FlowStory, task db_sdk.FlowTask) string {
	return strings.Join([]string{
		def,
		"# @plan\n" + plan,
		"# @story\nname: " + story.StoryName + "\ndefinition: " + story.StoryDefinition + "\naim: " + story.StoryAim,
		"# @task\nname: " + task.TaskName + "\ndefinition: " + task.TaskDefinition,
	}, "\n\n")
}
