package vfs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"sync"
)

type Disk struct {
	mu   sync.Mutex
	root *os.Root
}

var _ FSService = (*Disk)(nil)

func NewDisk(dir string) (*Disk, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("vfs: create %s: %w", dir, err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("vfs: open %s: %w", dir, err)
	}

	return &Disk{root: root}, nil
}

func (d *Disk) Exists(name string) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	file, err := cleanNonRoot(name)
	if err != nil {
		return false, err
	}

	_, err = d.root.Lstat(file)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("vfs: check exists %s: %w", name, err)
	}

	return true, nil
}
func (d *Disk) WriteFile(name string, content string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	file, err := cleanNonRoot(name)
	if err != nil {
		return err
	}

	if dir := path.Dir(file); dir != rootDir {
		if err := d.root.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("vfs: create dir %s: %w", dir, err)
		}
	}
	return d.root.WriteFile(file, []byte(content), 0o644)
}

func (d *Disk) ReadFile(name string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	file, err := cleanNonRoot(name)
	if err != nil {
		return "", err
	}

	content, err := d.root.ReadFile(file)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

func (d *Disk) DeleteFile(name string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	file, err := cleanNonRoot(name)
	if err != nil {
		return err
	}

	if d.isDir(file) {
		return fmt.Errorf("%w: %s", ErrIsDir, name)
	}

	return d.root.Remove(file)
}

func (d *Disk) ReadDir(name string) ([]Entry, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	dir, err := cleanPath(name)
	if err != nil {
		return nil, err
	}

	items, err := fs.ReadDir(d.root.FS(), dir)
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(items))
	for _, item := range items {
		entries = append(entries, Entry{Name: item.Name(), Dir: item.IsDir()})
	}

	return entries, nil
}

func (d *Disk) CreateDir(name string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	dir, err := cleanPath(name)
	if err != nil {
		return err
	}

	if dir == rootDir {
		return nil
	}

	return d.root.MkdirAll(dir, 0o755)
}

func (d *Disk) DeleteDir(name string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	dir, err := cleanPath(name)
	if err != nil {
		return err
	}

	if !d.isDir(dir) {
		return fmt.Errorf("%w: %s", ErrNotDir, name)
	}

	return d.root.RemoveAll(dir)
}

func (d *Disk) isDir(name string) bool {
	info, err := d.root.Lstat(name)
	if err != nil {
		return false
	}

	return info.IsDir()
}
