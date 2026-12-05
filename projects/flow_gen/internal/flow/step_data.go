package flow

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/parse"
)

var (
	ErrNoTasks      = errors.New("no tasks in answer")
	ErrMissingField = errors.New("missing field in answer")
)

type TaskPlan struct {
	Stories []TaskStory `json:"stories"`
}

type TaskStory struct {
	StoryName       string     `json:"story_name"`
	StoryDefinition string     `json:"story_definition"`
	StoryAim        string     `json:"story_aim"`
	Tasks           []TaskItem `json:"tasks"`
}

type TaskItem struct {
	TaskName       string `json:"task_name"`
	TaskDefinition string `json:"task_definition"`
}

func ExtractSchemaFromDefinition(def *parse.MDFlowStep, defaultSchema map[string]any) (map[string]any, error) {
	format, ok := parse.ParseFormat(def)
	if !ok || strings.TrimSpace(format.Body) == "" {
		return defaultSchema, nil
	}

	schema, err := ParseFormatToToolShema(format.Body)
	if err != nil {
		return defaultSchema, nil
	}

	return schema, err
}

func ParseFormatToToolShema(format string) (map[string]any, error) {
	jsonMap := make(map[string]any)
	if err := json.Unmarshal([]byte(format), &jsonMap); err != nil {
		return nil, fmt.Errorf("parse format to tool schema: %w", err)
	}

	shemaType := jsonMapToShema(jsonMap)
	return shemaType, nil
}

func jsonMapToShema(jsonMap any) map[string]any {
	switch v := jsonMap.(type) {
	case map[string]any:
		properties := make(map[string]any, len(v))
		for key, value := range v {
			properties[key] = jsonMapToShema(value)
		}
		return ToObject(properties, slices.Sorted(maps.Keys(v))...)
	case []any:
		items := map[string]any{"type": "string"}
		if len(v) > 0 {
			items = jsonMapToShema(v[0])
		}
		return map[string]any{"type": "array", "items": items}
	case float64:
		if v == math.Trunc(v) {
			return map[string]any{"type": "integer"}
		}
		return map[string]any{"type": "number"}
	case bool:
		return map[string]any{"type": "boolean"}
	case nil:
		return map[string]any{"type": "null"}
	default:
		return map[string]any{"type": "string"}
	}
}

func ToObject(properties map[string]any, required ...string) map[string]any {
	slices.Sort(required)

	return map[string]any{
		"type":                 "object",
		"properties":           properties,
		"required":             required,
		"additionalProperties": false,
	}
}

func ParseTaskPlan(text string) (TaskPlan, error) {
	var plan TaskPlan
	if err := json.Unmarshal([]byte(text), &plan); err != nil {
		return plan, fmt.Errorf("tasks answer: %w", err)
	}
	return plan, plan.Validate()
}

func (p TaskPlan) Validate() error {
	if len(p.Stories) == 0 {
		return ErrNoTasks
	}
	for i, story := range p.Stories {
		if blank(story.StoryName) || blank(story.StoryDefinition) {
			return fmt.Errorf("%w: story %d", ErrMissingField, i+1)
		}
		if len(story.Tasks) == 0 {
			return fmt.Errorf("%w: story %s", ErrNoTasks, story.StoryName)
		}
		for j, task := range story.Tasks {
			if blank(task.TaskName) || blank(task.TaskDefinition) {
				return fmt.Errorf("%w: story %s task %d", ErrMissingField, story.StoryName, j+1)
			}
		}
	}
	return nil
}

func blank(text string) bool { return strings.TrimSpace(text) == "" }
