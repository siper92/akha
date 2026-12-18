package site

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai/tools"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/metrics"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

var (
	_ SiteCreateStep                     = (*storyStep)(nil)
	_ flow.FlowTask[string, ai.Response] = (*implementTask)(nil)
)

type storyStep struct {
	cnf   StepConfig
	brief string
	story db_sdk.FlowStory
}

func storyStepID(story db_sdk.FlowStory) flow.StepID {
	return flow.StepID(fmt.Sprintf("story_%d", story.Position))
}

func (st *storyStep) ID() flow.StepID { return storyStepID(st.story) }

func (st *storyStep) Execute(ctx context.Context, s *service.FlowService, d *BuildData) (flow.Result, error) {
	tasks, err := s.DB().Tasks(ctx, st.story.ID)
	if err != nil {
		return flow.Result{}, err
	}

	utils.Debug("step %s: story %q, %d tasks", st.ID(), st.story.StoryName, len(tasks))

	for _, task := range tasks {
		if task.TaskStatus == db.StatusCompleted {
			utils.Debug("step %s: task %d %q skipped, already completed", st.ID(), task.Position, task.TaskName)
			continue
		}
		if err := st.runTask(ctx, s, d, task); err != nil {
			return flow.Result{}, fmt.Errorf("task %s: %w", task.TaskName, err)
		}
	}

	return flow.Result{
		Outcome: flow.OutcomeOK,
		Message: fmt.Sprintf("%s, %d tasks", st.story.StoryName, len(tasks)),
	}, nil
}

func (st *storyStep) runTask(ctx context.Context, s *service.FlowService, d *BuildData, task db_sdk.FlowTask) error {
	if err := s.DB().StartTask(ctx, task.ID); err != nil {
		return err
	}

	utils.Debug("step %s: task %d %q start", st.ID(), task.Position, task.TaskName)
	err := st.implement(ctx, s, d, task)
	if err != nil {
		utils.Debug("step %s: task %d %q failed: %v", st.ID(), task.Position, task.TaskName, err)
	} else {
		utils.Debug("step %s: task %d %q end", st.ID(), task.Position, task.TaskName)
	}

	return errors.Join(err, s.DB().FinishTask(context.WithoutCancel(ctx), task.ID, err))
}

func (st *storyStep) implement(ctx context.Context, s *service.FlowService, d *BuildData, task db_sdk.FlowTask) error {
	id := st.taskFileID(task)
	prompt := st.prompt(task)
	if err := saveTaskFile(s, d, st.story, task, kindInput, inputFile(id), prompt); err != nil {
		return err
	}

	taskTools := tools.Files(s.Output())
	if s.SourceMap() != nil {
		taskTools = append(taskTools, tools.SourceMap(s.SourceMap())...)
	}

	worker := &implementTask{cnf: st.cnf, client: s.AI(), tools: taskTools}
	started := time.Now()
	callCtx := ai.WithCallScope(ctx, ai.CallScope{StepID: string(ImplementStepID), TaskID: task.ID})
	resp, err := worker.Process(callCtx, prompt)
	duration := time.Since(started)

	saveCtx := context.WithoutCancel(ctx)
	return errors.Join(
		err,
		saveTaskFile(s, d, st.story, task, kindOutput, outputFile(id), resp.Text),
		s.Metrics().Task(saveCtx, st.scope(task), resp, duration),
	)
}

func (st *storyStep) taskFileID(task db_sdk.FlowTask) flow.StepID {
	return flow.StepID(fmt.Sprintf("%s/%s_task_%d", ImplementStepID, st.ID(), task.Position))
}

func (st *storyStep) scope(task db_sdk.FlowTask) metrics.Scope {
	return metrics.Scope{
		StepID:   string(st.ID()),
		ParentID: string(ImplementStepID),
		TaskID:   task.ID,
	}
}

func (st *storyStep) prompt(task db_sdk.FlowTask) string {
	return strings.Join([]string{
		st.brief,
		"# @story\nname: " + st.story.StoryName + "\ndefinition: " + st.story.StoryDefinition + "\naim: " + st.story.StoryAim,
		"# @task\nname: " + task.TaskName + "\ndefinition: " + task.TaskDefinition,
	}, "\n\n")
}

type implementTask struct {
	cnf    StepConfig
	client ai.Client
	tools  []ai.Tool
}

func (t *implementTask) Process(ctx context.Context, prompt string) (ai.Response, error) {
	return t.client.Run(ctx, t.cnf.request(prompt, t.tools...))
}
