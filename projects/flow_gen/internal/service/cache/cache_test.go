package cache_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/service/cache"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

func cacheOpen(t *testing.T, dir string, flow string) cache.Cache {
	t.Helper()

	c, err := cache.New(&utils.Config{CacheDir: dir}, flow)
	if err != nil {
		t.Fatalf("cache.New: %v", err)
	}

	return c
}

func TestCacheCreatesFlowDir(t *testing.T) {
	dir := t.TempDir()
	cacheOpen(t, dir, "flow_a")

	info, err := os.Stat(filepath.Join(dir, "flow_a"))
	if err != nil || !info.IsDir() {
		t.Fatalf("flow cache dir: %v", err)
	}
}

func TestCacheGetPutDelete(t *testing.T) {
	c := cacheOpen(t, t.TempDir(), "flow_a")

	cases := []struct {
		key   string
		value string
	}{
		{"plain", "v1"},
		{"with/slash", "v2"},
		{"empty", ""},
	}

	for _, tc := range cases {
		t.Run(tc.key, func(t *testing.T) {
			if _, ok, err := c.Get(tc.key); err != nil || ok {
				t.Fatalf("Get before Put = %v, %v", ok, err)
			}

			if err := c.Put(tc.key, tc.value); err != nil {
				t.Fatalf("Put: %v", err)
			}

			got, ok, err := c.Get(tc.key)
			if err != nil || !ok || got != tc.value {
				t.Fatalf("Get = %q, %v, %v; want %q", got, ok, err, tc.value)
			}

			if err := c.Put(tc.key, tc.value+"-new"); err != nil {
				t.Fatalf("Put overwrite: %v", err)
			}
			if got, _, _ := c.Get(tc.key); got != tc.value+"-new" {
				t.Fatalf("Get after overwrite = %q", got)
			}

			if err := c.Delete(tc.key); err != nil {
				t.Fatalf("Delete: %v", err)
			}
			if _, ok, err := c.Get(tc.key); err != nil || ok {
				t.Fatalf("Get after Delete = %v, %v", ok, err)
			}
		})
	}
}

func TestCacheFS(t *testing.T) {
	dir := t.TempDir()
	c := cacheOpen(t, dir, "flow_a")

	if c.FS() == nil {
		t.Fatalf("FS is nil")
	}

	if err := c.FS().WriteFile("scratch.txt", "data"); err != nil {
		t.Fatalf("FS write: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(dir, "flow_a", "scratch.txt"))
	if err != nil || string(got) != "data" {
		t.Fatalf("FS file on disk = %q, %v", got, err)
	}

	if err := c.Put("k", "v"); err != nil {
		t.Fatalf("Put: %v", err)
	}
	entries, err := c.FS().ReadDir(".")
	if err != nil || len(entries) != 2 {
		t.Fatalf("FS entries = %+v, %v", entries, err)
	}
}

func TestCachePerFlowIsolation(t *testing.T) {
	dir := t.TempDir()
	a := cacheOpen(t, dir, "flow_a")
	b := cacheOpen(t, dir, "flow_b")

	if err := a.Put("k", "from a"); err != nil {
		t.Fatalf("Put: %v", err)
	}

	if _, ok, err := b.Get("k"); err != nil || ok {
		t.Fatalf("flow_b sees flow_a entry: %v, %v", ok, err)
	}

	again := cacheOpen(t, dir, "flow_a")
	got, ok, err := again.Get("k")
	if err != nil || !ok || got != "from a" {
		t.Fatalf("reopened flow_a = %q, %v, %v", got, ok, err)
	}
}
