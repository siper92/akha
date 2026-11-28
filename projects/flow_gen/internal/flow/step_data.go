package flow

import "errors"

const tasksSchema = `{
    "stories": [
        {
            "story_id": "<story_id>",
            "story_description": "<story_description>",
            "tasks": [
                {
                "task_id": "<task_id>",
                "task_name": "<task_name>",
                "task_description": "<task_description>"
                }
            ]
        }
    ]
}`

var (
	ErrNoTasks      = errors.New("no tasks in answer")
	ErrMissingField = errors.New("missing field in answer")
)

type TaskPlan struct {
	Stories []TaskStory `json:"stories"`
}

type TaskStory struct {
	StoryID          string     `json:"story_id"`
	StoryDescription string     `json:"story_description"`
	Tasks            []TaskItem `json:"tasks"`
}

type TaskItem struct {
	TaskID          string `json:"task_id"`
	TaskName        string `json:"task_name"`
	TaskDescription string `json:"task_description"`
}
