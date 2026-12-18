package site

import (
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
)

type StepConfig struct {
	Model        ai.AIModelLevel
	SystemPrompt string
	Format       map[string]any
	MaxTasks     int
	MaxStories   int
}

func withDefaults(cnf StepConfig, systemPrompt string, format map[string]any) StepConfig {
	if cnf.Model == "" {
		cnf.Model = ai.GetConfigModelLevel()
	}

	if cnf.SystemPrompt == "" {
		cnf.SystemPrompt = systemPrompt
	}

	if cnf.Format == nil {
		cnf.Format = format
	}

	return cnf
}

func (c StepConfig) request(prompt string, tools ...ai.Tool) ai.Request {
	return ai.Request{
		System: c.SystemPrompt,
		Prompt: prompt,
		Model:  c.Model,
		Format: c.Format,
		Tools:  tools,
	}
}
