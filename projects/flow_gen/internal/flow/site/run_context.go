package site

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

// the structure of a flow run folder:
//
//	<run>/gen.db                 - the flow run database
//	<run>/metrics.jsonl          - the metrics of the run
//	<run>/prompts/<n>.<step>/... - the step definitions at the flow init
//	<run>/exec/flow_input        - the flow input
//	<run>/exec/<timestamp>/...   - the step input and output of one execution
const (
	RunDBFile     = "gen.db"
	RunPromptsDir = "prompts"
	RunExecDir    = "exec"

	execDirFormat = "2006_01_02_15_04_05"
)

var flowInputPath = path.Join(RunExecDir, flowInputFile)

type StoreFunc func(ctx context.Context, path string) (db.Store, error)

type RunContext struct {
	Name     string
	Dir      string
	ExecDir  string
	Store    db.Store
	Files    vfs.FSService
	StepDefs fs.FS
}

func (rc RunContext) ExecPath() string {
	return filepath.Join(rc.Dir, filepath.FromSlash(rc.ExecDir))
}

func runExists(cacheDir string, name string) bool {
	_, err := os.Stat(filepath.Join(cacheDir, name, RunDBFile))
	return err == nil
}

func openRunContext(ctx context.Context, p Params, name string) (RunContext, error) {
	dir := filepath.Join(p.CacheDir, name)
	files, err := vfs.NewDisk(dir)
	if err != nil {
		return RunContext{}, err
	}

	rc := RunContext{
		Name:     name,
		Dir:      dir,
		ExecDir:  path.Join(RunExecDir, time.Now().Format(execDirFormat)),
		Files:    files,
		StepDefs: p.StepDefs,
	}

	if err := files.CreateDir(ctx, rc.ExecDir); err != nil {
		return RunContext{}, err
	}

	rc.Store, err = p.OpenStore(ctx, filepath.Join(dir, RunDBFile))
	if err != nil {
		return RunContext{}, err
	}

	return rc, nil
}

func (rc RunContext) setup(ctx context.Context, input string) error {
	if err := rc.Files.WriteFile(ctx, flowInputPath, input); err != nil {
		return err
	}

	return rc.copyPrompts(ctx)
}

func (rc RunContext) copyPrompts(ctx context.Context) error {
	defs, err := fs.Sub(rc.StepDefs, stepDefsDir)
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

		return rc.Files.WriteFile(ctx, path.Join(RunPromptsDir, name), string(content))
	})
}

func (rc RunContext) close(err *error) {
	if *err != nil && rc.Store != nil {
		*err = errors.Join(*err, rc.Store.Close())
	}
}
