package site

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/metrics"
)

var (
	_ flow.Observer = (*stepObserver)(nil)
	_ flow.Observer = (*storyObserver)(nil)
)

type stepObserver struct {
	runID    int64
	cacheDir string
	store    db.Store
	metrics  metrics.Service
}

func (o *stepObserver) StepStarted(ctx context.Context, id flow.StepID) error {
	return o.store.StartStep(
		ctx,
		o.runID,
		string(id),
		filepath.Join(o.cacheDir, inputFile(id)),
		filepath.Join(o.cacheDir, outputFile(id)),
	)
}

func (o *stepObserver) StepFinished(ctx context.Context, record flow.StepRecord) error {
	cause := record.Err
	if cause == nil && record.Result.Outcome != flow.OutcomeOK {
		cause = fmt.Errorf("%w: outcome %s", flow.ErrStepFailed, record.Result.Outcome)
	}

	return errors.Join(
		o.store.FinishStep(ctx, o.runID, string(record.Step), cause),
		o.metrics.Step(ctx, string(record.Step), record.Duration),
	)
}

type storyObserver struct {
	metrics metrics.Service
}

func (o *storyObserver) StepStarted(context.Context, flow.StepID) error { return nil }

func (o *storyObserver) StepFinished(ctx context.Context, record flow.StepRecord) error {
	return o.metrics.Step(ctx, string(record.Step), record.Duration)
}
