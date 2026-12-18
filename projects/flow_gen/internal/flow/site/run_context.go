package site

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/version"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

type RunContext = flow.RunContext

type StoreFunc func(ctx context.Context, path string) (db.Store, error)

func runExists(runDir string, name string) bool {
	_, err := os.Stat(filepath.Join(runDir, name, runctx.DBFile))

	return err == nil
}

func openRunContext(ctx context.Context, p SiteBuildParams, name string, input string) (RunContext, error) {
	dir := filepath.Join(p.CacheDir, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return RunContext{}, fmt.Errorf("run context: create %s: %w", dir, err)
	}

	disk, err := vfs.NewDisk(dir)
	if err != nil {
		return RunContext{}, err
	}

	store, err := p.OpenStore(ctx, filepath.Join(dir, runctx.DBFile))
	if err != nil {
		return RunContext{}, err
	}

	versions, err := version.New(version.Params{Root: disk, Context: name, Kind: "site"})
	if err != nil {
		_ = store.Close()
		return RunContext{}, err
	}

	layout := runctx.NewLayout(name)
	rc := RunContext{
		FlowID:    name,
		VirtualFS: disk,
		ExecDir:   layout.FlowDir(),
		Store:     store,
		StepDefs:  p.StepDefs,
		RootDir:   dir,
		Layout:    layout,
		Versions:  versions,
		TaskInput: input,
	}

	if err := rc.Init(ctx); err != nil {
		_ = store.Close()
		return RunContext{}, err
	}

	return rc, nil
}

func closeOnError(rc *RunContext, err *error) {
	if *err != nil {
		_ = rc.Close()
	}
}
