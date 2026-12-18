package site

import (
	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
)

var _ flow.DataStore = (*BuildData)(nil)

var (
	InputKey     = flow.NewKey[string]("input")
	ClarifyKey   = flow.NewKey[string]("clarify")
	PlanKey      = flow.NewKey[string]("plan")
	TasksKey     = flow.NewKey[flow.TaskPlan]("tasks")
	TasksRawKey  = flow.NewKey[string]("tasks_raw")
	ImplementKey = flow.NewKey[string]("implement")
)

var stepOutputs = map[flow.StepID]flow.Key[string]{
	ClarifyStepID:   ClarifyKey,
	PlanStepID:      PlanKey,
	TasksStepID:     TasksRawKey,
	ImplementStepID: ImplementKey,
}

type BuildData struct {
	*flow.MemDataStore
	RunID  int64
	Layout runctx.Layout
}

func NewBuildData(runID int64, input string) *BuildData {
	d := &BuildData{MemDataStore: flow.NewMemDataStore(), RunID: runID}
	InputKey.Set(d, input)
	return d
}
