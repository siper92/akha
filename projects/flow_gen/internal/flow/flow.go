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
	steps     map[StepID]FlowStep[FlowService, DataStore]
	stepGraph StepGraph
	startStep StepID
	name      string
}

type NewFLowParams struct {
	Name      string
	Steps     []FlowStep[FlowService, DataStore]
	StartStep StepID
	StepGraph StepGraph
}

func NewBasicFlow(p NewFLowParams) *BasicFlow {
	var stepsMap = make(map[StepID]FlowStep[FlowService, DataStore])
	for _, step := range p.Steps {
		stepsMap[step.ID()] = step
	}

	return &BasicFlow{
		name:      p.Name,
		runID:     time.Now().Format(dataIDFormat),
		startStep: p.StartStep,
		steps:     stepsMap,
		stepGraph: p.StepGraph,
	}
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
