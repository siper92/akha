package flow

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

var (
	_ FlowMachine[ServiceProvider] = (*BasicFlow[ServiceProvider, DataStore])(nil)
	_ RunInfo                      = (*runInfo)(nil)
)

type Observer interface {
	StepStarted(ctx context.Context, id StepID) error
	StepFinished(ctx context.Context, record StepRecord) error
}

type BasicFlow[S ServiceProvider, D DataStore] struct {
	mu       sync.RWMutex
	params   NewFlowParams[S, D]
	steps    map[StepID]FlowStep[S, D]
	current  StepID
	history  []StepRecord
	observer Observer
}

type NewFlowParams[S ServiceProvider, D DataStore] struct {
	Name      string
	RunID     string
	Steps     []FlowStep[S, D]
	StartStep StepID
	StepGraph StepGraph
	Services  S
	Data      D
	Observer  Observer
}

func NewBasicFlow[S ServiceProvider, D DataStore](p NewFlowParams[S, D]) *BasicFlow[S, D] {
	steps := make(map[StepID]FlowStep[S, D], len(p.Steps))
	for _, step := range p.Steps {
		steps[step.ID()] = step
	}

	return &BasicFlow[S, D]{
		params:   p,
		steps:    steps,
		current:  p.StartStep,
		observer: p.Observer,
	}
}

func (b *BasicFlow[S, D]) Name() string { return b.params.Name }

func (b *BasicFlow[S, D]) Info() RunInfo {
	b.mu.RLock()
	defer b.mu.RUnlock()

	return runInfo{
		runID:   b.params.RunID,
		name:    b.params.Name,
		current: b.current,
		history: slices.Clone(b.history),
	}
}

func (b *BasicFlow[S, D]) Run(ctx context.Context) FlowResult {
	var (
		last StepID
		err  error
	)
	id := b.params.StartStep
	utils.Debug("flow %s: run=%s start, first step: %s", b.params.Name, b.params.RunID, id)

	for id != FinalStepID {
		if id == ErrorStepID {
			return b.result(StatusFailed, last, err)
		}

		if ctx.Err() != nil {
			return b.result(StatusCancelled, last, ctx.Err())
		}

		step, ok := b.steps[id]
		if !ok {
			return b.result(StatusFailed, last, fmt.Errorf("%w: %s", ErrStepNotFound, id))
		}

		b.setCurrent(id)
		last = id

		record, observeErr := b.execute(ctx, step)
		if observeErr != nil {
			return b.result(StatusFailed, last, errors.Join(record.Err, observeErr))
		}

		err = stepError(record)
		id = GetNextStepID(id, record.Result.Outcome, b.params.StepGraph)
		utils.Debug("flow %s: step %s -> %s", b.params.Name, last, id)
	}

	b.setCurrent(FinalStepID)
	return b.result(StatusCompleted, last, nil)
}

func (b *BasicFlow[S, D]) execute(ctx context.Context, step FlowStep[S, D]) (StepRecord, error) {
	record := StepRecord{Step: step.ID(), StartedAt: time.Now()}
	utils.Debug("flow %s: step %s start", b.params.Name, record.Step)
	if b.observer != nil {
		if err := b.observer.StepStarted(ctx, record.Step); err != nil {
			return record, err
		}
	}

	record.Result, record.Err = step.Execute(ctx, b.params.Services, b.params.Data)
	record.Duration = time.Since(record.StartedAt)
	if record.Err != nil {
		record.Result.Outcome = OutcomeFail
		utils.Debug("flow %s: step %s error: %v", b.params.Name, record.Step, record.Err)
	}
	utils.Debug("flow %s: step %s end, outcome: %s in %s", b.params.Name, record.Step, record.Result.Outcome, record.Duration)

	b.mu.Lock()
	b.history = append(b.history, record)
	b.mu.Unlock()

	if b.observer != nil {
		return record, b.observer.StepFinished(context.WithoutCancel(ctx), record)
	}

	return record, nil
}

func (b *BasicFlow[S, D]) setCurrent(id StepID) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.current = id
}

func (b *BasicFlow[S, D]) result(status Status, last StepID, err error) FlowResult {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if status == StatusFailed && errors.Is(err, context.Canceled) {
		status = StatusCancelled
	}
	utils.Debug("flow %s: run=%s end, status: %v, last step: %s", b.params.Name, b.params.RunID, status, last)

	return FlowResult{
		RunID:    b.params.RunID,
		Status:   status,
		LastStep: last,
		History:  slices.Clone(b.history),
		Err:      err,
	}
}

func stepError(record StepRecord) error {
	if record.Err != nil {
		return fmt.Errorf("%w: %s: %w", ErrStepFailed, record.Step, record.Err)
	}
	return fmt.Errorf("%w: %s: outcome %s %s", ErrStepFailed, record.Step, record.Result.Outcome, record.Result.Message)
}

type runInfo struct {
	runID   string
	name    string
	current StepID
	history []StepRecord
}

func (r runInfo) RunID() string { return r.runID }

func (r runInfo) FlowName() string { return r.name }

func (r runInfo) CurrentStep() StepID { return r.current }

func (r runInfo) History() []StepRecord { return r.history }
