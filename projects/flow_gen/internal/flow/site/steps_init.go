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
	def, err := GetClarifyDef()
	if err != nil {
		panic("failed to get clarify definition: " + err.Error())
	}

	format, err := flow.ExtractSchemaFromDefinition(def, nil)
	if err != nil {
		panic("failed to get clarify schema: " + err.Error())
	}

	return &askStep{
		id: ClarifyStepID,
		cnf: stepConfig{
			Model:        ai.GetConfigModelLevel(),
			SystemPrompt: askSystemPrompt,
			Format:       format,
		},
		def:    def,
		input:  InputKey,
		output: ClarifyKey,
	}
}

func DefaultTaskSchema() map[string]any {
	text := map[string]any{"type": "string"}
	return flow.ToObject(map[string]any{
		"stories": map[string]any{
			"type": "array",
			"items": flow.ToObject(map[string]any{
				"story_name":       text,
				"story_definition": text,
				"story_aim":        text,
				"tasks": map[string]any{
					"type": "array",
					"items": flow.ToObject(map[string]any{
						"task_name":       text,
						"task_definition": text,
					}, "task_name", "task_definition")},
			}, "story_name", "story_definition", "story_aim", "tasks")},
	}, "stories")
}

func NewPlanStep() SiteCreateStep {
	def, err := GetPlanDef()
	if err != nil {
		panic("failed to get plan definition: " + err.Error())
	}

	format, err := flow.ExtractSchemaFromDefinition(def, nil)
	if err != nil {
		panic("failed to get plan schema: " + err.Error())
	}

	return &askStep{
		id: PlanStepID,
		cnf: stepConfig{
			Model:        ai.GetConfigModelLevel(),
			SystemPrompt: askSystemPrompt,
			Format:       format,
		},
		def:    def,
		input:  ClarifyKey,
		output: PlanKey,
	}
}

func NewTaskStep() SiteCreateStep {
	def, err := GetTaskDef()
	if err != nil {
		panic("failed to get task definition: " + err.Error())
	}

	format, err := flow.ExtractSchemaFromDefinition(def, DefaultTaskSchema())
	if err != nil {
		panic("failed to get task schema: " + err.Error())
	}

	return &askStep{
		id: TasksStepID,
		cnf: stepConfig{
			Model:        ai.GetConfigModelLevel(),
			SystemPrompt: askSystemPrompt,
			Format:       format,
		},
		def:    def,
		input:  PlanKey,
		output: TasksRawKey,
		handle: saveTaskPlan,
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

func NewImplementStep() SiteCreateStep {
	def, err := GetImplementDef()
	if err != nil {
		panic("failed to get implement definition: " + err.Error())
	}

	return &implementStep{
		cnf: stepConfig{
			Model:        ai.GetConfigModelLevel(),
			SystemPrompt: implementSystemPrompt,
		},
		def: def,
	}
}
