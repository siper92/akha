package vfs

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
)

type Disk struct {
	root *os.Root
}

var _ FSService = (*Disk)(nil)

func NewDisk(dir string) (*Disk, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("vfs: create %s: %w", dir, err)
	}

	return OpenDisk(dir)
}

func OpenDisk(dir string) (*Disk, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("vfs: open %s: %w", dir, err)
	}

	return &Disk{root: root}, nil
}

func (d *Disk) WriteFile(_ context.Context, name string, content string) error {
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

func (d *Disk) ReadFile(_ context.Context, name string) (string, error) {
	file, err := cleanNonRoot(name)
	if err != nil {
		return "", err
	}

	content, err := d.root.ReadFile(file)
	if err != nil {
		return "", notFound(name, err)
	}

	return string(content), nil
}

func (d *Disk) DeleteFile(_ context.Context, name string) error {
	file, err := cleanNonRoot(name)
	if err != nil {
		return err
	}

	info, err := d.root.Lstat(file)
	if err != nil {
		return notFound(name, err)
	}
	if info.IsDir() {
		return fmt.Errorf("%w: %s", ErrIsDir, name)
	}
	return notFound(name, d.root.Remove(file))
}

func (d *Disk) ReadDir(_ context.Context, name string) ([]Entry, error) {
	dir, err := cleanPath(name)
	if err != nil {
		return nil, err
	}

	items, err := fs.ReadDir(d.root.FS(), dir)
	if err != nil {
		return nil, notFound(name, err)
	}

	entries := make([]Entry, 0, len(items))
	for _, item := range items {
		entries = append(entries, Entry{Name: item.Name(), Dir: item.IsDir()})
	}
	return entries, nil
}

func (d *Disk) CreateDir(_ context.Context, name string) error {
	dir, err := cleanPath(name)
	if err != nil {
		return err
	}

	if dir == rootDir {
		return nil
	}

	return d.root.MkdirAll(dir, 0o755)
}

func (d *Disk) DeleteDir(_ context.Context, name string) error {
	dir, err := cleanNonRoot(name)
	if err != nil {
		return err
	}

	info, err := d.root.Lstat(dir)
	if err != nil {
		return notFound(name, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: %s", ErrNotDir, name)
	}
	return d.root.RemoveAll(dir)
}

func notFound(name string, err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	return err
}
