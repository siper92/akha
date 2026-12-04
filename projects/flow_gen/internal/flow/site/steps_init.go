package site

import (
	"context"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
)

const (
	askSystemPrompt = "You prepare the work for generating a website. " +
		"Nobody can answer questions, state an assumption for everything that is missing."

	implementSystemPrompt = "You implement a website task by task. " +
		"The only way to create or change files is with the provided tools."
)

func NewClarifyStep() SiteCreateStep {
	return &askStep{
		id:     ClarifyStepID,
		cnf:    stepConfig{Model: ai.GetConfigModelLevel(), SystemPrompt: askSystemPrompt},
		def:    GetClarifyDef,
		input:  InputKey,
		output: ClarifyKey,
	}
}

func NewPlanStep() SiteCreateStep {
	return &askStep{
		id:     PlanStepID,
		cnf:    stepConfig{Model: ai.GetConfigModelLevel(), SystemPrompt: askSystemPrompt},
		def:    GetPlanDef,
		input:  ClarifyKey,
		output: PlanKey,
	}
}

func NewTaskStep() SiteCreateStep {
	return &askStep{
		id: TasksStepID,
		cnf: stepConfig{
			Model:        ai.GetConfigModelLevel(),
			SystemPrompt: askSystemPrompt,
			Format:       flow.TasksSchema(),
		},
		def:    GetTaskDef,
		input:  PlanKey,
		output: TasksRawKey,
		handle: saveTaskPlan,
	}
}

func NewImplementStep() SiteCreateStep {
	return &implementStep{
		cnf: stepConfig{Model: ai.GetConfigModelLevel(), SystemPrompt: implementSystemPrompt},
		def: GetImplementDef,
	}
}

func saveTaskPlan(ctx context.Context, s *service.FlowService, d *BuildData, text string) error {
	plan, err := flow.ParseTaskPlan(text)
	if err != nil {
		return err
	}

	if err := s.DB().ReplaceStories(ctx, d.RunID, toStories(plan)); err != nil {
		return err
	}

	TasksKey.Set(d, plan)
	return nil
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
