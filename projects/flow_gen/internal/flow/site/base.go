package site

import (
	"errors"
	"io/fs"

	"github.com/siper92/akha/projects/flow_gen"
	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/parse"
)

var ErrAsk = errors.New("task failed")

type Data struct {
	Input    string
	Clarify  string
	Plan     string
	Tasks    flow.TaskPlan
	TasksRaw string
	StoryIDs []int64
}

const (
	ClarifyStepID   flow.StepID = "clarify"
	PlanStepID      flow.StepID = "plan"
	TasksStepID     flow.StepID = "tasks"
	ImplementStepID flow.StepID = "implement"
)

func getSiteFS() (fs.FS, error) {
	task, err := fs.Sub(flow_gen.Steps, "steps/site")
	if err != nil {
		return nil, err
	}

	return task, nil
}

func GetClarifyDef(s Data) (*parse.MDFlowStep, error) {
	return readStepDef("1.clarify/clarify.md")
}

func GetPlanDef(s Data) (*parse.MDFlowStep, error) {
	return readStepDef("2.plan/plan.md")
}

func GetTaskDef(s Data) (*parse.MDFlowStep, error) {
	return readStepDef("3.tasks/tasks.md")
}

func readStepDef(path string) (*parse.MDFlowStep, error) {
	siteFs, err := getSiteFS()
	if err != nil {
		return nil, err
	}

	b, err := fs.ReadFile(siteFs, path)
	if err != nil {
		return nil, err
	}

	return parse.Parse(string(b))
}

var SiteFlowGraph = map[flow.StepID]map[flow.Outcome]flow.Transition{
	ClarifyStepID: {
		flow.OutcomeOK: {
			Next: PlanStepID,
		},
	},
	PlanStepID: {
		flow.OutcomeOK: {
			Next: TasksStepID,
		},
	},
	TasksStepID: {
		flow.OutcomeOK: {
			Next: ImplementStepID,
		},
	},
	ImplementStepID: {
		flow.OutcomeOK: {
			Next: flow.FinalStepID,
		},
	},
}
