package utils_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

var cfgEnvKeys = []string{"RUN_DIR", "RUN_DB", "SOURCE_MAP_PATH", "SOURCE_MAP_ROOT", "SOURCE_MAP_PRIVATE", "RECORD_CALLS"}

func cfgFile(t *testing.T, content string) string {
	t.Helper()

	p := filepath.Join(t.TempDir(), "test.env")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	for _, k := range cfgEnvKeys {
		t.Setenv(k, "")
	}

	return p
}

func TestConfigDefaults(t *testing.T) {
	cfg, err := utils.Load(cfgFile(t, ""))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	cases := []struct {
		name string
		got  string
		want string
	}{
		{"RunDir", cfg.RunDir, "_env/runs"},
		{"RunDB", cfg.RunDB, "gen.db"},
		{"SourceMapPath", cfg.SourceMapPath, "_env/.dev_cache/source_map_flow_gen_latest.goyml"},
		{"SourceMapRoot", cfg.SourceMapRoot, "."},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Fatalf("%s = %q, want %q", tc.name, tc.got, tc.want)
		}
	}

	if !cfg.SourceMapPrivate || !cfg.RecordCalls {
		t.Fatalf("bool defaults = private %v, record %v; want true, true", cfg.SourceMapPrivate, cfg.RecordCalls)
	}
}

func TestConfigEnvOverride(t *testing.T) {
	path := cfgFile(t, "")
	t.Setenv("RUN_DIR", "/tmp/runs")
	t.Setenv("RUN_DB", "other.db")
	t.Setenv("SOURCE_MAP_PATH", "/tmp/sm_latest.goyml")
	t.Setenv("SOURCE_MAP_ROOT", "/tmp/mod")
	t.Setenv("SOURCE_MAP_PRIVATE", "false")
	t.Setenv("RECORD_CALLS", "false")

	cfg, err := utils.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.RunDir != "/tmp/runs" || cfg.RunDB != "other.db" || cfg.SourceMapPath != "/tmp/sm_latest.goyml" || cfg.SourceMapRoot != "/tmp/mod" {
		t.Fatalf("env override = %+v", cfg)
	}
	if cfg.SourceMapPrivate || cfg.RecordCalls {
		t.Fatalf("bool override = private %v, record %v; want false, false", cfg.SourceMapPrivate, cfg.RecordCalls)
	}
}

func TestConfigFileValues(t *testing.T) {
	cfg, err := utils.Load(cfgFile(t, "RUN_DIR=from_file/runs\nRUN_DB=file.db\nRECORD_CALLS=false\n"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.RunDir != "from_file/runs" || cfg.RunDB != "file.db" || cfg.RecordCalls {
		t.Fatalf("file values = %+v", cfg)
	}
}

func TestConfigValidate(t *testing.T) {
	cases := []struct {
		name string
		env  string
	}{
		{"blank run dir", "RUN_DIR"},
		{"blank run db", "RUN_DB"},
		{"blank source map path", "SOURCE_MAP_PATH"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := cfgFile(t, "")
			t.Setenv(tc.env, "   ")

			if _, err := utils.Load(path); !errors.Is(err, utils.ErrInvalid) {
				t.Fatalf("Load err = %v, want ErrInvalid", err)
			}
		})
	}
}

func TestStopRun(t *testing.T) {
	if got := utils.StopRun(42, nil); got != 42 {
		t.Fatalf("StopRun = %d", got)
	}

	if got := utils.StopRun("value", nil); got != "value" {
		t.Fatalf("StopRun = %q", got)
	}
}
