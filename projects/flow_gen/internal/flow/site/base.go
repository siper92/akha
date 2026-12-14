package site

import (
	"errors"
	"io/fs"
	"strings"

	"github.com/siper92/akha/projects/flow_gen"
	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/parse"
)

var (
	ErrAsk         = errors.New("task failed")
	ErrEmptyAnswer = errors.New("empty answer")
	ErrFlowData    = errors.New("flow data is missing")
	ErrEmptyInput  = errors.New("input is empty")
)

const (
	ClarifyStepID   flow.StepID = "clarify"
	PlanStepID      flow.StepID = "plan"
	TasksStepID     flow.StepID = "tasks"
	ImplementStepID flow.StepID = "implement"

	flowInputFile = "flow_input"
	stepDefsDir   = "_defs/steps/site"
)

func GetClarifyDef() (*parse.MDFlowStep, error) {
	return readStepDef("1.clarify/clarify.md")
}

func GetPlanDef() (*parse.MDFlowStep, error) {
	return readStepDef("2.plan/plan.md")
}

func GetTaskDef() (*parse.MDFlowStep, error) {
	return readStepDef("3.tasks/tasks.md")
}

func GetImplementDef() (*parse.MDFlowStep, error) {
	return readStepDef("4.implement/implement.md")
}

func readStepDef(path string) (*parse.MDFlowStep, error) {
	b, err := fs.ReadFile(flow_gen.Steps, stepDefsDir+"/"+path)
	if err != nil {
		return nil, err
	}

	return parse.Parse(string(b))
}

func defText(def *parse.MDFlowStep) string {
	format, ok := parse.ParseFormat(def)
	emptyFormat := ok && strings.TrimSpace(format.Body) == ""

	parts := []string{}
	for _, section := range def.Content() {
		switch section.Title().ID() {
		case parse.ID_SECTION_KEY, parse.RATE_SECTION_KEY:
			continue
		case parse.ANSWERS_SECTION_KEY:
			if emptyFormat {
				continue
			}
		}
		parts = append(parts, section.String())
	}

	return strings.Join(parts, "\n\n")
}

func inputFile(id flow.StepID) string { return string(id) + "_input.md" }

func outputFile(id flow.StepID) string {
	if id == TasksStepID {
		return string(id) + "_output.json"
	}

	return string(id) + "_output.md"
}

var SiteFlowGraph = flow.StepGraph{
	ClarifyStepID:   {flow.OutcomeOK: {Next: PlanStepID}},
	PlanStepID:      {flow.OutcomeOK: {Next: TasksStepID}},
	TasksStepID:     {flow.OutcomeOK: {Next: ImplementStepID}},
	ImplementStepID: {flow.OutcomeOK: {Next: flow.FinalStepID}},
}

var siteStepOrder = []flow.StepID{ClarifyStepID, PlanStepID, TasksStepID, ImplementStepID}
