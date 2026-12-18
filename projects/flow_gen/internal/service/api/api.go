package api

import (
	"fmt"

	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

type Provider interface {
	AI() ai.Client
	Recorded(rec ai.CallRecorder) Provider
}

type provider struct {
	client ai.Client
	record bool
}

var _ Provider = (*provider)(nil)

func New(cfg *utils.Config) (Provider, error) {
	if cfg == nil {
		return nil, fmt.Errorf("api: config is required")
	}

	return &provider{client: ai.NewAnthropic(cfg), record: cfg.RecordCalls}, nil
}

func (p *provider) AI() ai.Client {
	return p.client
}

func (p *provider) Recorded(rec ai.CallRecorder) Provider {
	if !p.record || rec == nil {
		return p
	}

	return &provider{client: ai.NewRecordingClient(p.client, rec), record: p.record}
}
