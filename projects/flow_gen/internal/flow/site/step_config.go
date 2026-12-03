package site

import (
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
)

type stepConfig struct {
	Model        ai.AIModelLevel
	SystemPrompt string
	Format       map[string]any
}

func (c stepConfig) request(prompt string, tools ...ai.Tool) ai.Request {
	return ai.Request{
		System: c.SystemPrompt,
		Prompt: prompt,
		Model:  c.Model,
		Format: c.Format,
		Tools:  tools,
	}
}
