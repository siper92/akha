package vfs

import (
	"context"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"
)

type Memory struct {
	mu    sync.RWMutex
	files map[string]string
	dirs  map[string]struct{}
}

var _ FSService = (*Memory)(nil)

func NewMemory() *Memory {
	return &Memory{
		files: map[string]string{},
		dirs:  map[string]struct{}{rootDir: {}},
	}
}

func (m *Memory) WriteFile(_ context.Context, name string, content string) error {
	file, err := cleanNonRoot(name)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isDir(file) {
		return fmt.Errorf("%w: %s", ErrIsDir, name)
	}

	if err := m.makeDirs(path.Dir(file)); err != nil {
		return err
	}
	m.files[file] = content
	return nil
}

func (m *Memory) ReadFile(_ context.Context, name string) (string, error) {
	file, err := cleanNonRoot(name)
	if err != nil {
		return "", err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.isDir(file) {
		return "", fmt.Errorf("%w: %s", ErrIsDir, name)
	}

	content, ok := m.files[file]
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrNotFound, name)
	}

	return content, nil
}

func (m *Memory) DeleteFile(_ context.Context, name string) error {
	file, err := cleanNonRoot(name)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isDir(file) {
		return fmt.Errorf("%w: %s", ErrIsDir, name)
	}

	if _, ok := m.files[file]; !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	delete(m.files, file)

	return nil
}

func (m *Memory) ReadDir(_ context.Context, name string) ([]Entry, error) {
	dir, err := cleanPath(name)
	if err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()
	if err := m.requireDir(dir, name); err != nil {
		return nil, err
	}

	entries := []Entry{}
	for item := range m.dirs {
		if item != rootDir && path.Dir(item) == dir {
			entries = append(entries, Entry{Name: path.Base(item), Dir: true})
		}
	}
	for item := range m.files {
		if path.Dir(item) == dir {
			entries = append(entries, Entry{Name: path.Base(item)})
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries, nil
}

func (m *Memory) CreateDir(_ context.Context, name string) error {
	dir, err := cleanPath(name)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	return m.makeDirs(dir)
}

func (m *Memory) DeleteDir(_ context.Context, name string) error {
	dir, err := cleanNonRoot(name)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.requireDir(dir, name); err != nil {
		return err
	}

	prefix := dir + "/"
	for item := range m.files {
		if strings.HasPrefix(item, prefix) {
			delete(m.files, item)
		}
	}
	for item := range m.dirs {
		if item == dir || strings.HasPrefix(item, prefix) {
			delete(m.dirs, item)
		}
	}
	return nil
}

func (m *Memory) isDir(name string) bool {
	_, ok := m.dirs[name]
	return ok
}

func (m *Memory) requireDir(dir string, name string) error {
	if m.isDir(dir) {
		return nil
	}
	if _, ok := m.files[dir]; ok {
		return fmt.Errorf("%w: %s", ErrNotDir, name)
	}
	return fmt.Errorf("%w: %s", ErrNotFound, name)
}

func (m *Memory) makeDirs(dir string) error {
	for cur := dir; cur != rootDir; cur = path.Dir(cur) {
		if _, ok := m.files[cur]; ok {
			return fmt.Errorf("%w: %s", ErrNotDir, cur)
		}
	}
	for cur := dir; cur != rootDir; cur = path.Dir(cur) {
		m.dirs[cur] = struct{}{}
	}
	return nil
}
