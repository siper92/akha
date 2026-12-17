package flow

import (
	"context"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

// the structure of a flow run folder:
//
//	<run>/context.db             - the flow run database
//	<run>/metrics.jsonl          - the metrics of the run
//	<run>/prompts/<n>.<step>/... - the step definitions at the flow init
//	<run>/exec/task_input        - the flow input
//	<run>/exec/<timestamp>/...   - the step input and output of one execution
const (
	runDBFile     = "context.db"
	runPromptsDir = "prompts"
	runExecDir    = "exec"

	execDirFormat = "2006_01_02_15_04_05"
)

type RunContextParams struct {
	BasePath  string
	StepDefs  fs.FS
	TaskInput string
	FlowID    string
}

type RunContext struct {
	FlowID    string
	VirtualFS vfs.FSService
	ExecDir   string
	Store     db.Store
	StepDefs  fs.FS
}

func NewRunContext(ctx context.Context, p RunContextParams) (*RunContext, error) {
	dir, err := filepath.Abs(p.BasePath)
	if err != nil {
		return nil, err
	}

	virDIr := utils.StopRun(vfs.NewDisk(dir))

	if p.FlowID == "" {
		p.FlowID = "gen_run_" + time.Now().Format(execDirFormat)
	}

	rc := &RunContext{
		FlowID:    p.FlowID,
		ExecDir:   path.Join(runExecDir, time.Now().Format(execDirFormat)),
		VirtualFS: virDIr,
		StepDefs:  p.StepDefs,
	}

	err = rc.Init(ctx)
	if err != nil {
		return nil, err
	}

	return rc, nil
}

func (rc *RunContext) Init(ctx context.Context) error {
	if !runExists(rc.Dir, rc.FlowID) {
		if err := rc.VirtualFS.CreateDir(path.Join(rc.FlowID, runExecDir)); err != nil {
			return err
		}
	}

	store, err := db.NewStore(ctx, path.Join(rc.Dir, rc.FlowID, runDBFile))
	if err != nil {
		return err
	}
	rc.Store = store

	return copyPrompts(rc.StepDefs, rc.VirtualFS)
}

func copyPrompts(stepDefs fs.FS, dir vfs.FSService) error {
	defs, err := fs.Sub(stepDefs, "steps")
	if err != nil {
		return err
	}

	return fs.WalkDir(defs, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		content, err := fs.ReadFile(defs, name)
		if err != nil {
			return err
		}

		return dir.WriteFile(path.Join(runPromptsDir, name), string(content))
	})
}

func runExists(runDir string, name string) bool {
	_, err := os.Stat(filepath.Join(runDir, name, runDBFile))
	return err == nil
}
