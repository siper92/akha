package site

import (
	"fmt"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/version"
	"github.com/siper92/akha/projects/flow_gen/internal/versionkey"
)

const (
	kindInput  = "input"
	kindOutput = "output"
	byFlow     = "flow"
)

func fileMeta() versionkey.Key {
	k, _ := versionkey.New(map[string]string{versionkey.KeyBy: byFlow})

	return k
}

func outputExt(id flow.StepID) string {
	if id == TasksStepID {
		return ".json"
	}

	return ".md"
}

func saveStepInput(s *service.FlowService, d *BuildData, id flow.StepID, content string) error {
	v := s.Versions()
	if v == nil {
		return s.Cache().WriteFile(inputFile(id), content)
	}

	_, err := v.Save(version.SaveParams{
		Path:      d.Layout.StepInput(string(id)),
		Content:   content,
		Step:      string(id),
		Kind:      kindInput,
		FlowRunID: d.RunID,
		Meta:      fileMeta(),
	})

	return err
}

func saveStepOutput(s *service.FlowService, d *BuildData, id flow.StepID, content string) error {
	v := s.Versions()
	if v == nil {
		return s.Cache().WriteFile(outputFile(id), content)
	}

	_, err := v.Save(version.SaveParams{
		Path:      d.Layout.StepOutput(string(id), outputExt(id)),
		Content:   content,
		Step:      string(id),
		Kind:      kindOutput,
		FlowRunID: d.RunID,
		Meta:      fileMeta(),
	})

	return err
}

func saveTaskFile(s *service.FlowService, d *BuildData, story db_sdk.FlowStory, task db_sdk.FlowTask, role string, legacy string, content string) error {
	v := s.Versions()
	if v == nil {
		return s.Cache().WriteFile(legacy, content)
	}

	_, err := v.Save(version.SaveParams{
		Path:      d.Layout.TaskFile(story.Position, task.Position, role),
		Content:   content,
		Step:      string(ImplementStepID),
		Kind:      role,
		Role:      fmt.Sprintf("task_%d_%s", task.ID, role),
		FlowRunID: d.RunID,
		Meta:      fileMeta(),
	})

	return err
}
