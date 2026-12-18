package ai

import (
	"context"
	"errors"
	"fmt"
)

type recordingClient struct {
	inner Client
	rec   CallRecorder
}

var _ Client = (*recordingClient)(nil)

func NewRecordingClient(inner Client, rec CallRecorder) Client {
	return &recordingClient{inner: inner, rec: rec}
}

func (r *recordingClient) Run(ctx context.Context, req Request) (Response, error) {
	resp, err := r.inner.Run(ctx, req)

	recErr := r.rec.RecordCall(CallRecord{
		Scope:    CallScopeFrom(ctx),
		Request:  req,
		Response: resp,
		Err:      err,
	})
	if recErr != nil {
		return resp, errors.Join(err, fmt.Errorf("ai: record call: %w", recErr))
	}

	return resp, err
}
