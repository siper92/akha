package sourcemap_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/service/sourcemap"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

const smModule = "example.com/smtest"

func smModuleDir(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	files := map[string]string{
		"go.mod":         "module " + smModule + "\n\ngo 1.27\n",
		"a.go":           "package smtest\n\nfunc Hello() string { return \"hi\" }\n\nfunc private() int { return 1 }\n",
		"sub/greeter.go": "package sub\n\ntype Greeter struct {\n\tName string\n}\n\nfunc NewGreeter(name string) Greeter { return Greeter{Name: name} }\n",
	}

	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	return dir
}

func smConfig(t *testing.T, root string, private bool) (*utils.Config, string) {
	t.Helper()

	out := t.TempDir()

	return &utils.Config{
		SourceMapRoot:    root,
		SourceMapPath:    filepath.Join(out, "source_map_smtest_latest.goyml"),
		SourceMapPrivate: private,
	}, out
}

func TestNewRequiresConfig(t *testing.T) {
	if _, err := sourcemap.New(nil); err == nil {
		t.Fatalf("New(nil) succeeded")
	}
}

func TestGenerateSourceMap(t *testing.T) {
	cfg, out := smConfig(t, smModuleDir(t), true)

	svc, err := sourcemap.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	sm, err := svc.GenerateSourceMap()
	if err != nil {
		t.Fatalf("GenerateSourceMap: %v", err)
	}

	if sm.Module != smModule {
		t.Fatalf("module = %q", sm.Module)
	}
	if sm.Generated.IsZero() {
		t.Fatalf("generated time is zero")
	}

	paths := []string{}
	for _, f := range sm.Files {
		paths = append(paths, f.Path)
	}
	for _, want := range []string{"a.go", "greeter.go"} {
		found := false
		for _, p := range paths {
			if strings.HasSuffix(p, want) {
				found = true
			}
		}
		if !found {
			t.Fatalf("files %v miss %s", paths, want)
		}
	}

	for _, part := range []string{"module: " + smModule, "Hello() string", "NewGreeter(name string) Greeter", "private() int"} {
		if !strings.Contains(sm.Text, part) {
			t.Fatalf("text misses %q:\n%s", part, sm.Text)
		}
	}

	latest, err := os.ReadFile(cfg.SourceMapPath)
	if err != nil || string(latest) != sm.Text {
		t.Fatalf("latest file differs from text: %v", err)
	}

	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatalf("read out dir: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("out dir entries = %d, want latest + dated copy", len(entries))
	}
	for _, e := range entries {
		if e.Name() == filepath.Base(cfg.SourceMapPath) {
			continue
		}
		if !strings.HasPrefix(e.Name(), "source_map_smtest_") || !strings.HasSuffix(e.Name(), ".goyml") || strings.Contains(e.Name(), "latest") {
			t.Fatalf("dated copy name = %q", e.Name())
		}
		dated, err := os.ReadFile(filepath.Join(out, e.Name()))
		if err != nil || string(dated) != sm.Text {
			t.Fatalf("dated copy differs: %v", err)
		}
	}
}

func TestGenerateSourceMapWithoutPrivate(t *testing.T) {
	cfg, _ := smConfig(t, smModuleDir(t), false)

	svc, err := sourcemap.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	sm, err := svc.GenerateSourceMap()
	if err != nil {
		t.Fatalf("GenerateSourceMap: %v", err)
	}

	if strings.Contains(sm.Text, "private() int") {
		t.Fatalf("private symbol listed without SourceMapPrivate")
	}
	if !strings.Contains(sm.Text, "Hello() string") {
		t.Fatalf("exported symbol missing")
	}
}

func TestGetSourceMapGeneratesWhenMissing(t *testing.T) {
	cfg, _ := smConfig(t, smModuleDir(t), true)

	svc, err := sourcemap.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	sm, err := svc.GetSourceMap()
	if err != nil {
		t.Fatalf("GetSourceMap: %v", err)
	}

	if !strings.Contains(sm.Text, "Hello() string") {
		t.Fatalf("generated text = %q", sm.Text)
	}

	if _, err := os.Stat(cfg.SourceMapPath); err != nil {
		t.Fatalf("source map not written: %v", err)
	}
}

func TestGetSourceMapReadsExisting(t *testing.T) {
	cfg, _ := smConfig(t, t.TempDir(), true)
	text := "module: example.com/existing\nfile: x.go\nimports:\ntypes:\nexports:\nprivate:\n"
	if err := os.WriteFile(cfg.SourceMapPath, []byte(text), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	svc, err := sourcemap.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	sm, err := svc.GetSourceMap()
	if err != nil {
		t.Fatalf("GetSourceMap: %v", err)
	}

	if sm.Text != text || sm.Module != "example.com/existing" {
		t.Fatalf("source map = %+v", sm)
	}
}
