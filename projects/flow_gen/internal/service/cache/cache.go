package cache

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

type Cache interface {
	Get(key string) (string, bool, error)
	Put(key string, value string) error
	Delete(key string) error
	FS() vfs.FSService
}

type diskCache struct {
	fs vfs.FSService
}

var _ Cache = (*diskCache)(nil)

func New(cfg *utils.Config, flow string) (Cache, error) {
	dir := filepath.Join(cfg.CacheDir, flow)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("cache: create dir: %w", err)
	}

	disk, err := vfs.NewDisk(dir)
	if err != nil {
		return nil, fmt.Errorf("cache: open: %w", err)
	}

	return &diskCache{fs: disk}, nil
}

func fileName(key string) string {
	return strings.NewReplacer("/", "_", "\\", "_").Replace(key)
}

func (c *diskCache) Get(key string) (string, bool, error) {
	name := fileName(key)
	exists, err := c.fs.Exists(name)
	if err != nil || !exists {
		return "", false, err
	}

	value, err := c.fs.ReadFile(name)
	if err != nil {
		return "", false, err
	}

	return value, true, nil
}

func (c *diskCache) Put(key string, value string) error {
	return c.fs.WriteFile(fileName(key), value)
}

func (c *diskCache) Delete(key string) error {
	name := fileName(key)
	exists, err := c.fs.Exists(name)
	if err != nil || !exists {
		return err
	}

	return c.fs.DeleteFile(name)
}

func (c *diskCache) FS() vfs.FSService {
	return c.fs
}
