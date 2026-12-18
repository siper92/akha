package site

import (
	"maps"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

const (
	defaultMaxTasks   = 10
	defaultMaxStories = 4
)

func DefaultStepConfigs(_ *utils.Config) map[flow.StepID]StepConfig {
	return map[flow.StepID]StepConfig{
		ClarifyStepID:   {Model: ai.LevelOpus},
		PlanStepID:      {Model: ai.LevelOpus},
		TasksStepID:     {Model: ai.LevelSonnet, MaxTasks: defaultMaxTasks, MaxStories: defaultMaxStories},
		ImplementStepID: {Model: ai.LevelHaiku},
	}
}

func DefaultSteps(cnf map[flow.StepID]StepConfig) []SiteCreateStep {
	return []SiteCreateStep{
		NewClarifyStep(cnf[ClarifyStepID]),
		NewPlanStep(cnf[PlanStepID]),
		NewTaskStep(cnf[TasksStepID]),
		NewImplementStep(cnf[ImplementStepID]),
	}
}

func DefaultGraph() flow.StepGraph {
	return maps.Clone(SiteFlowGraph)
}
