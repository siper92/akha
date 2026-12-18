package ai

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

var (
	ErrRefused       = errors.New("ai: request refused")
	ErrTruncated     = errors.New("ai: response hit max tokens")
	ErrContextWindow = errors.New("ai: context window exceeded")
	ErrMaxRounds     = errors.New("ai: max tool rounds reached")
	ErrBadInput      = errors.New("ai: bad tool input")
	ErrUnknownLevel  = errors.New("ai: unknown model level")
)

type Client interface {
	Run(ctx context.Context, req Request) (Response, error)
}

type Tool interface {
	Name() string
	Description() string
	Schema() Schema
	Call(ctx context.Context, input json.RawMessage) (string, error)
}

type Schema struct {
	Properties map[string]any
	Required   []string
}

type AIModelLevel string

const (
	AIModelLevelBasic    AIModelLevel = "basic"
	AIModelLevelAdvanced AIModelLevel = "advanced"
	AIModelLevelExpert   AIModelLevel = "expert"

	LevelHaiku  = AIModelLevelBasic
	LevelSonnet = AIModelLevelAdvanced
	LevelOpus   = AIModelLevelExpert
)

type Usage struct {
	InputTokens      int64
	OutputTokens     int64
	CacheReadTokens  int64
	CacheWriteTokens int64
}

type Request struct {
	System string
	Prompt string
	Model  AIModelLevel
	Tools  []Tool
	Format map[string]any
}

type Response struct {
	Text      string
	Model     string
	ToolCalls int
	Rounds    int
	Usage     Usage
	Duration  time.Duration
}

func GetConfigModelLevel() AIModelLevel {
	c := utils.Get()
	if strings.Contains(c.Model, "haiku") {
		return AIModelLevelBasic
	} else if strings.Contains(c.Model, "sonnet") {
		return AIModelLevelAdvanced
	} else if strings.Contains(c.Model, "opus") {
		return AIModelLevelExpert
	}

	return AIModelLevelBasic
}
