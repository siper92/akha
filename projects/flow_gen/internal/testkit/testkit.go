package testkit

import (
	"context"
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
)

const (
	CtxBasic     = "ctx_basic"
	CtxBasicKind = "site"
	DBFileName   = "gen.db"

	PlanDefPath        = "prompts/2.plan/plan.md"
	ClarifyDefPath     = "prompts/1.clarify/clarify.md"
	ClarifyInputPath   = "exec/ctx_basic/clarify_input.md"
	ClarifyOutputPath  = "exec/ctx_basic/clarify_output.md"
	TasksOutputPath    = "exec/ctx_basic/tasks_output.json"
	FlowInputPath      = "exec/flow_input"
	PlanDefV1          = "# plan\n\nPlan v1."
	PlanDefV2          = "# plan\n\nPlan v2."
	ClarifyDefContent  = "# clarify\n\nAsk questions about the task."
	FlowInputContent   = "build a landing page"
	CtxBasicFileCount  = 5
	CtxBasicPlanHead   = 2
	ctxBasicEmbeddedAt = "testdata/ctx_basic"
)

//go:embed all:testdata/ctx_basic
var ctxBasicFS embed.FS

func RunContextDir(t testing.TB) string {
	t.Helper()

	sub, err := fs.Sub(ctxBasicFS, ctxBasicEmbeddedAt)
	if err != nil {
		t.Fatalf("testkit: sub fs: %v", err)
	}

	dir := filepath.Join(t.TempDir(), CtxBasic)
	if err := os.CopyFS(dir, sub); err != nil {
		t.Fatalf("testkit: copy run context: %v", err)
	}

	return dir
}

func OpenRepo(t testing.TB, dir string) db.Repository {
	t.Helper()

	repo, err := db.OpenRepository(context.Background(), filepath.Join(dir, DBFileName))
	if err != nil {
		t.Fatalf("testkit: open repository: %v", err)
	}

	t.Cleanup(func() { _ = repo.Close() })

	return repo
}
