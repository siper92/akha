package site

import (
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
)

// StepConfig is the step configuration passed from main to the New*Step constructors.
// The constructor fills the empty SystemPrompt and Format with the step defaults.
type StepConfig struct {
	Model        ai.AIModelLevel
	SystemPrompt string
	Format       map[string]any
}

// withDefaults returns the first config with the empty fields set to the given defaults.
func withDefaults(config []StepConfig, systemPrompt string, format map[string]any) StepConfig {
	var cnf StepConfig
	if len(config) > 0 {
		cnf = config[0]
	}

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
