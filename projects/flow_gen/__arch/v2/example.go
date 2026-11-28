package v2

import "context"

type StepID string
type Outcome string

type IStep interface {
	ID() StepID
	Execute(ctx context.Context) (Outcome, error)
}

type IFlowHistory interface {
}

type IFlowResult interface {
	RunID() string
	Status() Status
	LastStep() StepID
	History() []IFlowHistory
	Err() error
}

type IFlow interface {
	GetStep(stepID StepID) (IStep, bool)
	Run(ctx context.Context) (Outcome, error)
}
