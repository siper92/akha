package site

import (
	"github.com/siper92/akha/projects/flow_gen/internal/flow"
)

var _ flow.DataStore = (*BuildData)(nil)

type BuildData struct {
	Input    string
	Clarify  string
	Plan     string
	Tasks    flow.TaskPlan
	TasksRaw string
	StoryIDs []int64
}

func (d BuildData) Get(key string) (any, bool) {
	//TODO implement me
	panic("implement me")
}

func (d BuildData) Has(key string) bool {
	//TODO implement me
	panic("implement me")
}

func (d BuildData) Keys() []string {
	//TODO implement me
	panic("implement me")
}

func (d BuildData) Set(key string, value any) {
	//TODO implement me
	panic("implement me")
}

func (d BuildData) Delete(key string) {
	//TODO implement me
	panic("implement me")
}
