package site

import (
	"context"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
)

const askSystemPrompt = "You prepare the work for generating a website. " +
	"Nobody can answer questions, state an assumption for everything that is missing."

func NewClarifyStep() SiteCreateStep {
	return &askStep{
		id:    ClarifyStepID,
		cnf:   askConfig{Model: ai.AIModelLevelExpert, SystemPrompt: askSystemPrompt},
		def:   GetClarifyDef,
		input: InputKey,
		handle: func(_ context.Context, _ *service.FlowService, d *BuildData, text string) error {
			ClarifyKey.Set(d, text)
			return nil
		},
	}
}

func NewPlanStep() SiteCreateStep {
	return &askStep{
		id:    PlanStepID,
		cnf:   askConfig{Model: ai.AIModelLevelExpert, SystemPrompt: askSystemPrompt},
		def:   GetPlanDef,
		input: ClarifyKey,
		handle: func(_ context.Context, _ *service.FlowService, d *BuildData, text string) error {
			PlanKey.Set(d, text)
			return nil
		},
	}
}

func NewTaskStep() SiteCreateStep {
	return &askStep{
		id: TasksStepID,
		cnf: askConfig{
			Model:        ai.AIModelLevelExpert,
			SystemPrompt: askSystemPrompt,
			Format:       flow.TasksSchema(),
		},
		def:   GetTaskDef,
		input: PlanKey,
		handle: func(ctx context.Context, s *service.FlowService, d *BuildData, text string) error {
			plan, err := flow.ParseTaskPlan(text)
			if err != nil {
				return err
			}
			if err := s.DB().ReplaceStories(ctx, d.RunID, toStories(plan)); err != nil {
				return err
			}
			TasksKey.Set(d, plan)
			TasksRawKey.Set(d, text)
			return nil
		},
	}
}
