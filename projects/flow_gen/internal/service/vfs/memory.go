package vfs

import (
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"
)

type MemoryFS[T comparable] struct {
	mu    sync.RWMutex
	files map[string]T
	dirs  map[string]struct{}
}

var _ FSService = (*MemoryFS[string])(nil)

func NewMemory[T comparable]() *MemoryFS[T] {
	return &MemoryFS[T]{
		files: map[string]T{},
		dirs:  map[string]struct{}{rootDir: {}},
	}
}

func (m *MemoryFS[T]) Exists(name string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.isDir(name) {
		return true, nil
	}

	if _, ok := m.files[name]; ok {
		return true, nil
	}

	return false, nil
}

func (m *MemoryFS[T]) WriteFile(name string, content T) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isDir(name) {
		return fmt.Errorf("%w: %s", ErrIsDir, name)
	}

	if err := m.makeDirs(path.Dir(name)); err != nil {
		return err
	}
	m.files[name] = content
	return nil
}

func (m *MemoryFS[T]) ReadFile(name string) (T, error) {
	var zero T
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.isDir(name) {
		return zero, fmt.Errorf("%w: %s", ErrIsDir, name)
	}

	content, ok := m.files[name]
	if !ok {
		return zero, fmt.Errorf("%w: %s", ErrNotFound, name)
	}

	return content, nil
}

func (m *MemoryFS[T]) DeleteFile(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isDir(name) {
		return fmt.Errorf("%w: %s", ErrIsDir, name)
	}

	if _, ok := m.files[name]; ok {
		delete(m.files, name)
	}

	return nil
}

func (m *MemoryFS[T]) ReadDir(name string) ([]Entry, error) {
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

func (m *MemoryFS[T]) CreateDir(name string) error {
	dir, err := cleanPath(name)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	return m.makeDirs(dir)
}

func (m *MemoryFS[T]) DeleteDir(name string) error {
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

func (m *MemoryFS[T]) isDir(name string) bool {
	_, ok := m.dirs[name]
	return ok
}

func (m *MemoryFS[T]) requireDir(dir string, name string) error {
	if m.isDir(dir) {
		return nil
	}
	if _, ok := m.files[dir]; ok {
		return fmt.Errorf("%w: %s", ErrNotDir, name)
	}

	return fmt.Errorf("%w: %s", ErrNotFound, name)
}

func (m *MemoryFS[T]) makeDirs(dir string) error {
	if m.isDir(dir) {
		return nil
	}

	if _, ok := m.files[dir]; ok {
		return fmt.Errorf("%w: %s", ErrNotDir, dir)
	}

	m.dirs[dir] = struct{}{}

	return nil
}
