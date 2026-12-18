package cache

import (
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

type memoryCache struct {
	fs vfs.FSService
}

var _ Cache = (*memoryCache)(nil)

func New(_ *utils.Config, _ string) (Cache, error) {
	return &memoryCache{fs: vfs.NewMemory[string]()}, nil
}

func fileName(key string) string {
	return strings.NewReplacer("/", "_", "\\", "_").Replace(key)
}

func (c *memoryCache) Get(key string) (string, bool, error) {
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

func (c *memoryCache) Put(key string, value string) error {
	return c.fs.WriteFile(fileName(key), value)
}

func (c *memoryCache) Delete(key string) error {
	name := fileName(key)
	exists, err := c.fs.Exists(name)
	if err != nil || !exists {
		return err
	}

	return c.fs.DeleteFile(name)
}

func (c *memoryCache) FS() vfs.FSService {
	return c.fs
}
