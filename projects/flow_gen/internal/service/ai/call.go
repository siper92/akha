package ai

import "context"

type CallScope struct {
	StepID string
	TaskID int64
}

type callScopeKey struct{}

func WithCallScope(ctx context.Context, s CallScope) context.Context {
	return context.WithValue(ctx, callScopeKey{}, s)
}

func CallScopeFrom(ctx context.Context) CallScope {
	s, _ := ctx.Value(callScopeKey{}).(CallScope)

	return s
}

type CallRecord struct {
	Scope    CallScope
	Request  Request
	Response Response
	Err      error
}

type CallRecorder interface {
	RecordCall(rec CallRecord) error
}
