package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/siper92/akha/projects/flow_gen/internal/cfg"
	"github.com/siper92/akha/projects/flow_gen/internal/debug"
)

var levelModels = map[AIModelLevel]string{
	AIModelLevelBasic:    "claude-haiku-5-5",
	AIModelLevelAdvanced: "claude-sonnet-5-5",
	AIModelLevelExpert:   "claude-opus-5-5",
}

type Anthropic struct {
	client    anthropic.Client
	model     string
	maxTokens int64
	maxRounds int
}

var _ Client = (*Anthropic)(nil)

func NewAnthropic(c *cfg.Config) *Anthropic {
	opts := []option.RequestOption{}
	if c.AnthropicAPIKey != "" {
		opts = append(opts, option.WithAPIKey(c.AnthropicAPIKey))
	}

	return &Anthropic{
		client:    anthropic.NewClient(opts...),
		model:     c.Model,
		maxTokens: c.MaxTokens,
		maxRounds: c.MaxToolRounds,
	}
}

func (a *Anthropic) Run(ctx context.Context, req Request) (Response, error) {
	model, err := a.modelFor(req.Model)
	if err != nil {
		return Response{}, err
	}

	tools := make(map[string]Tool, len(req.Tools))
	for _, tool := range req.Tools {
		tools[tool.Name()] = tool
	}

	conv := &conversation{
		api:   a,
		req:   req,
		model: model,
		tools: tools,
		messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(req.Prompt)),
		},
		out: Response{Model: model},
	}

	debug.Debug("ai: call start: model=%s level=%q tools=%d format=%t", model, req.Model, len(req.Tools), len(req.Format) > 0)
	if req.System != "" {
		debug.Debug("ai: system:\n%s", req.System)
	}
	//debug.Debug("ai: input:\n%s", req.Prompt)

	start := time.Now()
	err = conv.exec(ctx)
	conv.out.Duration = time.Since(start)

	usage := conv.out.Usage
	debug.Debug("ai: call end: model=%s rounds=%d tool_calls=%d tokens in=%d out=%d cache_read=%d cache_write=%d in %s",
		model, conv.out.Rounds, conv.out.ToolCalls, usage.InputTokens, usage.OutputTokens,
		usage.CacheReadTokens, usage.CacheWriteTokens, conv.out.Duration)
	if err != nil {
		debug.Debug("ai: call failed: model=%s: %v", model, err)
	}

	return conv.out, err
}

func (a *Anthropic) modelFor(level AIModelLevel) (string, error) {
	if level == "" {
		return a.model, nil
	}

	model, ok := levelModels[level]
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrUnknownLevel, level)
	}
	return model, nil
}

type conversation struct {
	api      *Anthropic
	req      Request
	model    string
	tools    map[string]Tool
	messages []anthropic.MessageParam
	out      Response
}

func (c *conversation) exec(ctx context.Context) error {
	for round := 0; round < c.api.maxRounds; round++ {
		debug.Debug("ai: round %d request: model=%s messages=%d", round+1, c.model, len(c.messages))
		started := time.Now()
		msg, err := c.send(ctx)
		c.record(msg)
		//if c.out.Text != "" {
		//	debug.Debug("ai: round %d output:\n%s", round+1, c.out.Text)
		//}
		if err != nil {
			return fmt.Errorf("ai: message: %w", err)
		}
		debug.Debug("ai: round %d response: model=%s stop=%s tokens in=%d out=%d in %s",
			round+1, msg.Model, msg.StopReason, msg.Usage.InputTokens, msg.Usage.OutputTokens, time.Since(started))

		switch msg.StopReason {
		case anthropic.StopReasonRefusal:
			return fmt.Errorf("%w: %s", ErrRefused, msg.StopDetails.Category)
		case anthropic.StopReasonMaxTokens:
			return ErrTruncated
		case anthropic.StopReasonModelContextWindowExceeded:
			return ErrContextWindow
		}

		c.messages = append(c.messages, msg.ToParam())

		switch msg.StopReason {
		case anthropic.StopReasonToolUse:
			results := c.callTools(ctx, msg)
			if err := ctx.Err(); err != nil {
				return fmt.Errorf("ai: tools: %w", err)
			}
			c.messages = append(c.messages, anthropic.NewUserMessage(results...))
		case anthropic.StopReasonPauseTurn:
			continue
		default:
			return nil
		}
	}

	return ErrMaxRounds
}

func (c *conversation) send(ctx context.Context) (*anthropic.Message, error) {
	msg := &anthropic.Message{}
	stream := c.api.client.Messages.NewStreaming(ctx, c.params())
	defer stream.Close()

	for stream.Next() {
		if err := msg.Accumulate(stream.Current()); err != nil {
			return msg, err
		}
	}

	return msg, stream.Err()
}

func (c *conversation) record(msg *anthropic.Message) {
	c.out.Rounds++
	c.out.Usage.InputTokens += msg.Usage.InputTokens
	c.out.Usage.OutputTokens += msg.Usage.OutputTokens
	c.out.Usage.CacheReadTokens += msg.Usage.CacheReadInputTokens
	c.out.Usage.CacheWriteTokens += msg.Usage.CacheCreationInputTokens

	var text strings.Builder
	for _, block := range msg.Content {
		if variant, ok := block.AsAny().(anthropic.TextBlock); ok {
			text.WriteString(variant.Text)
		}
	}
	c.out.Text = text.String()
}

func (c *conversation) params() anthropic.MessageNewParams {
	params := anthropic.MessageNewParams{
		Model:     c.model,
		MaxTokens: c.api.maxTokens,
		Messages:  c.messages,
		Tools:     c.toolParams(),
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffortHigh,
		},
	}

	if c.req.System != "" {
		params.System = []anthropic.TextBlockParam{{Text: c.req.System}}
	}
	if len(c.req.Format) > 0 {
		params.OutputConfig.Format = anthropic.JSONOutputFormatParam{Schema: c.req.Format}
	}

	return params
}

func (c *conversation) toolParams() []anthropic.ToolUnionParam {
	var params []anthropic.ToolUnionParam
	for _, tool := range c.req.Tools {
		schema := tool.Schema()
		param := anthropic.ToolParam{
			Name:        tool.Name(),
			Description: anthropic.String(tool.Description()),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: schema.Properties,
				Required:   schema.Required,
			},
		}
		params = append(params, anthropic.ToolUnionParam{OfTool: &param})
	}

	return params
}

func (c *conversation) callTools(ctx context.Context, msg *anthropic.Message) []anthropic.ContentBlockParamUnion {
	results := []anthropic.ContentBlockParamUnion{}
	for _, block := range msg.Content {
		if use, ok := block.AsAny().(anthropic.ToolUseBlock); ok {
			results = append(results, c.call(ctx, use))
		}
	}
	c.out.ToolCalls += len(results)

	return results
}

func (c *conversation) call(ctx context.Context, use anthropic.ToolUseBlock) anthropic.ContentBlockParamUnion {
	debug.Debug("ai: tool %s input:\n%s", use.Name, use.Input)

	tool, ok := c.tools[use.Name]
	if !ok {
		debug.Warn("ai: tool %s unknown", use.Name)
		return anthropic.NewToolResultBlock(use.ID, "unknown tool: "+use.Name, true)
	}

	result, err := tool.Call(ctx, use.Input)
	if err != nil {
		debug.Warn("ai: tool %s failed: %v", use.Name, err)
		return anthropic.NewToolResultBlock(use.ID, err.Error(), true)
	}

	debug.Debug("ai: tool %s ok: %d bytes, output:\n%s", use.Name, len(result), result)
	return anthropic.NewToolResultBlock(use.ID, result, false)
}
