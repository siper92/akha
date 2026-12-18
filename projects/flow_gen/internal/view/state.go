package view

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
	"github.com/siper92/akha/projects/flow_gen/internal/versionkey"
	"github.com/siper92/akha/projects/flow_gen/internal/view/nav"
)

const keyDoc = "doc"

type stepInfo struct {
	ID       string
	Order    int
	Status   string
	Versions int
	Head     int
}

type state struct {
	ctx       context.Context
	root      vfs.FSService
	rootDir   string
	meta      runctx.Meta
	tree      runctx.Node
	files     map[string]struct{}
	fileList  []string
	repo      db.Repository
	run       db_sdk.FlowRun
	hasRun    bool
	params    nav.Params
	stepList  []stepInfo
	storyList []db_sdk.FlowStory
}

func keyGet(k versionkey.Key, name string) string {
	v, _ := versionkey.Get(k, name)

	return v
}

func keyString(k versionkey.Key) string {
	if k == nil {
		return ""
	}

	return k.String()
}

func safePath(p string) bool {
	return p != "" && p != "." && fs.ValidPath(p)
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0
	}

	return n
}

func statusFor(err error) int {
	if errors.Is(err, versionkey.ErrInvalidKey) {
		return http.StatusBadRequest
	}

	return http.StatusInternalServerError
}

func normStatus(s string) string {
	switch strings.ToLower(s) {
	case "":
		return ""
	case "done", "completed", "complete", "success", "succeeded":
		return "done"
	case "failed", "error", "errored":
		return "failed"
	case "running", "started", "in_progress", "in-progress":
		return "running"
	}

	return "pending"
}

func statusClass(s string) string {
	switch s {
	case "done", "failed", "running", "pending":
		return "badge-" + s
	}

	return ""
}

func (s *server) load(r *http.Request, writable bool) (*state, error) {
	if err := r.ParseForm(); err != nil {
		return nil, fmt.Errorf("form: %w", err)
	}

	params, err := nav.Parse(r.Form)
	if err != nil {
		return nil, fmt.Errorf("params: %w", err)
	}

	root, err := vfs.NewDisk(s.params.Root)
	if err != nil {
		return nil, fmt.Errorf("root: %w", err)
	}

	st := &state{ctx: r.Context(), root: root, rootDir: s.params.Root, params: params, files: map[string]struct{}{}}

	st.meta, err = runctx.ReadMeta(root)
	if err != nil {
		return nil, fmt.Errorf("meta: %w", err)
	}

	st.tree, err = runctx.ReadTree(root, st.meta)
	if err != nil {
		return nil, fmt.Errorf("tree: %w", err)
	}

	st.collectFiles(st.tree)

	if err := st.openRepo(writable); err != nil {
		return nil, err
	}

	if err := st.pickRun(); err != nil {
		st.close()

		return nil, err
	}

	return st, nil
}

func (st *state) collectFiles(n runctx.Node) {
	for _, c := range n.Children {
		if c.Dir {
			st.collectFiles(c)

			continue
		}

		st.files[c.Path] = struct{}{}
		st.fileList = append(st.fileList, c.Path)
	}
}

func (st *state) openRepo(writable bool) error {
	dbPath := filepath.Join(st.rootDir, runctx.DBFile)
	if _, err := os.Stat(dbPath); err != nil {
		return nil
	}

	var repo db.Repository
	var err error
	if writable {
		repo, err = db.OpenRepository(st.ctx, dbPath)
	} else {
		repo, err = db.OpenReadOnly(st.ctx, dbPath)
	}

	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}

	st.repo = repo

	return nil
}

func (st *state) close() {
	if st.repo == nil {
		return
	}

	_ = st.repo.Close()
}

func (st *state) pickRun() error {
	if st.repo == nil {
		return nil
	}

	runs, err := st.repo.Queries().ListFlowRuns(st.ctx)
	if err != nil {
		return fmt.Errorf("runs: %w", err)
	}

	for _, run := range runs {
		if st.params.Run == "" || run.Name == st.params.Run {
			st.run = run
			st.hasRun = true

			break
		}
	}

	return nil
}

func (st *state) contextName() string {
	if st.meta.Context != "" {
		return st.meta.Context
	}

	return filepath.Base(st.rootDir)
}

func (st *state) stepDirs() []stepInfo {
	var steps []stepInfo
	for _, c := range st.tree.Children {
		if !c.Dir || c.Name != runctx.PromptsDir {
			continue
		}

		for _, d := range c.Children {
			if !d.Dir {
				continue
			}

			if order, id, ok := runctx.ParseStepDir(d.Name); ok {
				steps = append(steps, stepInfo{ID: id, Order: order})
			}
		}
	}

	slices.SortFunc(steps, func(a, b stepInfo) int { return cmp.Compare(a.Order, b.Order) })

	return steps
}

func (st *state) steps() ([]stepInfo, error) {
	steps := st.stepDirs()
	idx := map[string]int{}
	for i, s := range steps {
		idx[s.ID] = i
	}

	add := func(id string) int {
		if i, ok := idx[id]; ok {
			return i
		}

		steps = append(steps, stepInfo{ID: id})
		idx[id] = len(steps) - 1

		return len(steps) - 1
	}

	for _, f := range st.meta.Files {
		if f.Step == "" {
			continue
		}

		i := add(f.Step)
		steps[i].Versions += len(f.Versions)
		steps[i].Head = max(steps[i].Head, f.Head)
	}

	if st.repo == nil {
		return steps, nil
	}

	q := st.repo.Queries()

	counts, err := q.ViewStepVersionCounts(st.ctx)
	if err != nil {
		return nil, fmt.Errorf("step counts: %w", err)
	}

	for _, row := range counts {
		if row.StepID == "" {
			continue
		}

		i := add(row.StepID)
		if steps[i].Versions == 0 {
			steps[i].Versions = int(row.Versions)
			steps[i].Head = int(row.Head)
		}
	}

	if !st.hasRun {
		return steps, nil
	}

	rows, err := q.ListFlowSteps(st.ctx, st.run.ID)
	if err != nil {
		return nil, fmt.Errorf("flow steps: %w", err)
	}

	for _, row := range rows {
		i := add(row.StepID)
		steps[i].Status = normStatus(row.Status)
	}

	for i := range steps {
		if steps[i].Status == "" {
			steps[i].Status = "pending"
		}
	}

	return steps, nil
}

func (st *state) loadNav() error {
	steps, err := st.steps()
	if err != nil {
		return err
	}

	st.stepList = steps

	if st.repo != nil && st.hasRun {
		stories, err := st.repo.Queries().ListFlowStories(st.ctx, st.run.ID)
		if err != nil {
			return fmt.Errorf("stories: %w", err)
		}

		st.storyList = stories
	}

	return nil
}
