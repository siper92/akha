package flow

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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

func TasksSchema() map[string]any {
	text := map[string]any{"type": "string"}
	task := object(map[string]any{
		"task_name":       text,
		"task_definition": text,
	}, "task_name", "task_definition")
	story := object(map[string]any{
		"story_name":       text,
		"story_definition": text,
		"story_aim":        text,
		"tasks":            map[string]any{"type": "array", "items": task},
	}, "story_name", "story_definition", "story_aim", "tasks")

	return object(map[string]any{
		"stories": map[string]any{"type": "array", "items": story},
	}, "stories")
}

func object(properties map[string]any, required ...string) map[string]any {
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
