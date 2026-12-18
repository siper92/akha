package runctx

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

type VersionEntry struct {
	Version  int       `yaml:"version"`
	Key      string    `yaml:"key"`
	Meta     string    `yaml:"meta"`
	Checksum string    `yaml:"checksum"`
	Snapshot string    `yaml:"snapshot"`
	Created  time.Time `yaml:"created"`
}

type FileEntry struct {
	Path     string         `yaml:"path"`
	Step     string         `yaml:"step"`
	Kind     string         `yaml:"kind"`
	Head     int            `yaml:"head"`
	Versions []VersionEntry `yaml:"versions"`
}

type Meta struct {
	Schema  int         `yaml:"schema"`
	Context string      `yaml:"context"`
	Kind    string      `yaml:"kind"`
	Files   []FileEntry `yaml:"files"`
}

func (m *Meta) Entry(path string) (FileEntry, bool) {
	for _, f := range m.Files {
		if f.Path == path {
			return f, true
		}
	}

	return FileEntry{}, false
}

func (m *Meta) Find(step string, kind string) (FileEntry, bool) {
	for _, f := range m.Files {
		if f.Step == step && f.Kind == kind {
			return f, true
		}
	}

	return FileEntry{}, false
}

func (m *Meta) Upsert(e FileEntry) {
	for i := range m.Files {
		if m.Files[i].Path == e.Path {
			m.Files[i] = e
			sortFiles(m.Files)

			return
		}
	}

	m.Files = append(m.Files, e)
	sortFiles(m.Files)
}

func sortFiles(files []FileEntry) {
	slices.SortStableFunc(files, func(a, b FileEntry) int {
		return strings.Compare(a.Path, b.Path)
	})
}

func normalize(m Meta) Meta {
	out := m
	if out.Schema == 0 {
		out.Schema = LayoutVersion
	}

	out.Files = make([]FileEntry, len(m.Files))
	for i, f := range m.Files {
		f.Versions = slices.Clone(f.Versions)
		slices.SortStableFunc(f.Versions, func(a, b VersionEntry) int {
			return a.Version - b.Version
		})

		f.Head = 0
		for j := range f.Versions {
			f.Versions[j].Created = f.Versions[j].Created.UTC()
			f.Head = max(f.Head, f.Versions[j].Version)
		}
		out.Files[i] = f
	}
	sortFiles(out.Files)

	return out
}

func ReadMeta(root vfs.FSService) (Meta, error) {
	exists, err := root.Exists(MetaFileName)
	if err != nil {
		return Meta{}, fmt.Errorf("meta exists: %w", err)
	}

	if !exists {
		return Meta{Schema: LayoutVersion}, nil
	}

	content, err := root.ReadFile(MetaFileName)
	if err != nil {
		return Meta{}, fmt.Errorf("meta read: %w", err)
	}

	var m Meta
	if err := yaml.Unmarshal([]byte(content), &m); err != nil {
		return Meta{}, fmt.Errorf("meta parse: %w", err)
	}

	return normalize(m), nil
}

func WriteMeta(root vfs.FSService, m Meta) error {
	out, err := yaml.Marshal(normalize(m))
	if err != nil {
		return fmt.Errorf("meta encode: %w", err)
	}

	if err := root.WriteFile(MetaFileName, string(out)); err != nil {
		return fmt.Errorf("meta write: %w", err)
	}

	return nil
}
