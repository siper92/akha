package flow

import (
	"context"
	"time"
)

var _ FlowMachine[FlowService] = (*BasicFlow)(nil)

const (
	dataIDFormat = "2006_01_02_15_04_05"
)

type BasicFlow struct {
	runID     string
	steps     []FlowStep[FlowService, DataStore]
	stepGraph StepGraph
	startStep StepID
	name      string
}

type NewFLowParams struct {
	Name      string
	StartStep StepID
}

func NewBasicFlow(p NewFLowParams) *BasicFlow {
	return &BasicFlow{
		startStep: p.StartStep,
		name:      p.Name,
		runID:     time.Now().Format(dataIDFormat),
	}
}

func (b *BasicFlow) Init(steps []FlowStep[FlowService, DataStore], stepGraph StepGraph) {
	b.runID = time.Now().Format(dataIDFormat)
	b.steps = steps
	b.stepGraph = stepGraph
}

func (b *BasicFlow) Run(ctx context.Context) FlowResult {
	//TODO implement me
	panic("implement me")
}

func (b *BasicFlow) Info() RunInfo {
	//TODO implement me
	panic("implement me")
}

func (b *BasicFlow) Name() string {
	return "basic_flow"
}
