package ai

import (
	"context"
	"sync"
)

const MockModel = "mock"

var _ Client = (*Mock)(nil)

type MockReply func(req Request) (Response, error)

type Mock struct {
	mu       sync.Mutex
	reply    MockReply
	requests []Request
}

func NewMock(reply MockReply) *Mock {
	return &Mock{reply: reply}
}

func NewMockText(text string) *Mock {
	return NewMock(func(Request) (Response, error) {
		return Response{Text: text, Model: MockModel, Rounds: 1}, nil
	})
}

func (m *Mock) Run(ctx context.Context, req Request) (Response, error) {
	if err := ctx.Err(); err != nil {
		return Response{}, err
	}

	m.mu.Lock()
	m.requests = append(m.requests, req)
	m.mu.Unlock()

	return m.reply(req)
}

func (m *Mock) Requests() []Request {
	m.mu.Lock()
	defer m.mu.Unlock()

	return append([]Request(nil), m.requests...)
}
