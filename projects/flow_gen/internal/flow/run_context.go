package flow

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/version"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
	"github.com/siper92/akha/projects/flow_gen/internal/versionkey"
)

const (
	runContextKind = "site"
	flowIDPrefix   = "site_gen_"
	flowIDFormat   = "2006_01_02_15_04_05"
	stepDefsDir    = "steps"
	byInit         = "init"
)

type RunContextParams struct {
	BasePath  string
	StepDefs  fs.FS
	TaskInput string
	FlowID    string
	StartStep StepID
	DBFile    string
}

type RunContext struct {
	FlowID    string
	VirtualFS vfs.FSService
	ExecDir   string
	Store     db.Store
	StepDefs  fs.FS
	RootDir   string
	Layout    runctx.Layout
	Repo      db.Repository
	Versions  version.Service
	TaskInput string
	StartStep StepID
}

func NewRunContext(ctx context.Context, p RunContextParams) (*RunContext, error) {
	base, err := filepath.Abs(p.BasePath)
	if err != nil {
		return nil, err
	}

	if p.FlowID == "" {
		p.FlowID = flowIDPrefix + time.Now().Format(flowIDFormat)
	}

	if p.DBFile == "" {
		p.DBFile = runctx.DBFile
	}

	root := filepath.Join(base, p.FlowID)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("run context: create %s: %w", root, err)
	}

	disk, err := vfs.NewDisk(root)
	if err != nil {
		return nil, err
	}

	repo, err := db.OpenRepository(ctx, filepath.Join(root, p.DBFile))
	if err != nil {
		return nil, err
	}

	row, err := repo.EnsureRunContext(ctx, p.FlowID, runContextKind)
	if err != nil {
		_ = repo.Close()
		return nil, err
	}

	versions, err := version.New(version.Params{
		Root:         disk,
		Store:        repo,
		RunContextID: row.ID,
		Context:      p.FlowID,
		Kind:         runContextKind,
	})
	if err != nil {
		_ = repo.Close()
		return nil, err
	}

	layout := runctx.NewLayout(p.FlowID)
	rc := &RunContext{
		FlowID:    p.FlowID,
		VirtualFS: disk,
		ExecDir:   layout.FlowDir(),
		Store:     repo,
		StepDefs:  p.StepDefs,
		RootDir:   root,
		Layout:    layout,
		Repo:      repo,
		Versions:  versions,
		TaskInput: p.TaskInput,
		StartStep: p.StartStep,
	}

	if err := rc.Init(ctx); err != nil {
		_ = repo.Close()
		return nil, err
	}

	return rc, nil
}

func (rc *RunContext) Init(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := rc.saveDefs(); err != nil {
		return err
	}

	return rc.saveInput()
}

func (rc *RunContext) OutputDir() string {
	return filepath.Join(rc.RootDir, runctx.OutputDir)
}

func (rc *RunContext) OpenOutput() (vfs.FSService, error) {
	dir := rc.OutputDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("output: create %s: %w", dir, err)
	}

	return vfs.NewDisk(dir)
}

func (rc *RunContext) Close() error {
	if rc.Repo != nil {
		return rc.Repo.Close()
	}

	if rc.Store != nil {
		return rc.Store.Close()
	}

	return nil
}

func initMeta() versionkey.Key {
	k, _ := versionkey.New(map[string]string{versionkey.KeyBy: byInit})

	return k
}

func (rc *RunContext) saveInput() error {
	if rc.TaskInput == "" {
		return nil
	}

	if _, err := rc.Versions.Head(runctx.FlowInputFile); err == nil {
		return nil
	}

	_, err := rc.Versions.Save(version.SaveParams{
		Path:    runctx.FlowInputFile,
		Content: rc.TaskInput,
		Kind:    "input",
		Meta:    initMeta(),
	})

	return err
}

func (rc *RunContext) saveDefs() error {
	if rc.StepDefs == nil {
		return nil
	}

	defs := rc.StepDefs
	if sub, err := fs.Sub(rc.StepDefs, stepDefsDir); err == nil {
		if info, err := fs.Stat(sub, "."); err == nil && info.IsDir() {
			defs = sub
		}
	}

	return fs.WalkDir(defs, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		_, step, ok := runctx.ParseStepDir(path.Dir(name))
		if !ok {
			return nil
		}

		target := path.Join(runctx.PromptsDir, name)
		if _, err := rc.Versions.Head(target); err == nil {
			return nil
		}

		content, err := fs.ReadFile(defs, name)
		if err != nil {
			return err
		}

		_, err = rc.Versions.Save(version.SaveParams{
			Path:    target,
			Content: string(content),
			Step:    step,
			Kind:    "def",
			Meta:    initMeta(),
		})

		return err
	})
}
