package version

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/versionkey"
)

func (s *service) Save(p SaveParams) (Saved, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	meta, err := runctx.ReadMeta(s.p.Root)
	if err != nil {
		return Saved{}, err
	}
	if meta.Context == "" {
		meta.Context = s.p.Context
	}
	if meta.Kind == "" {
		meta.Kind = s.p.Kind
	}

	entry, _ := meta.Entry(p.Path)
	entry.Path = p.Path
	if p.Step != "" {
		entry.Step = p.Step
	}
	if p.Kind != "" {
		entry.Kind = p.Kind
	}

	next := entry.Head + 1
	key, err := buildKey(entry.Kind, entry.Step, next)
	if err != nil {
		return Saved{}, err
	}

	metaKey := versionkey.Merge(nil, p.Meta)
	sum := sha256.Sum256([]byte(p.Content))
	saved := Saved{
		Path:     p.Path,
		Version:  next,
		Key:      key,
		Meta:     metaKey,
		Checksum: hex.EncodeToString(sum[:]),
		Snapshot: runctx.SnapshotPath(p.Path, next),
		Created:  time.Now().UTC().Truncate(time.Second),
	}

	if err := writeFile(s.p.Root, saved.Path, p.Content); err != nil {
		return Saved{}, err
	}
	if err := writeFile(s.p.Root, saved.Snapshot, p.Content); err != nil {
		return Saved{}, err
	}

	var row int64
	if s.p.Store != nil {
		fv, err := s.p.Store.SaveFileVersion(context.Background(), db.FileVersionInput{
			RunContextID: s.p.RunContextID,
			Path:         saved.Path,
			Step:         entry.Step,
			Kind:         entry.Kind,
			Key:          key.String(),
			Meta:         metaKey.String(),
			Checksum:     saved.Checksum,
			Snapshot:     saved.Snapshot,
		})
		if err != nil {
			return Saved{}, fmt.Errorf("version: save row: %w", err)
		}
		row = fv.ID
	}

	entry.Head = next
	entry.Versions = append(entry.Versions, runctx.VersionEntry{
		Version:  next,
		Key:      key.String(),
		Meta:     metaKey.String(),
		Checksum: saved.Checksum,
		Snapshot: saved.Snapshot,
		Created:  saved.Created,
	})
	meta.Upsert(entry)
	if err := runctx.WriteMeta(s.p.Root, meta); err != nil {
		return Saved{}, err
	}

	if s.p.Store != nil && p.FlowRunID > 0 && p.Step != "" {
		role := p.Role
		if role == "" {
			role = p.Kind
		}
		if err := s.p.Store.BindStepVersion(context.Background(), p.FlowRunID, p.Step, role, row); err != nil {
			return Saved{}, fmt.Errorf("version: bind: %w", err)
		}
	}

	return saved, nil
}

func (s *service) Head(path string) (Saved, error) {
	all, err := s.Versions(path)
	if err != nil {
		return Saved{}, err
	}

	if len(all) == 0 {
		return Saved{}, fmt.Errorf("%w: %s", ErrNotFound, path)
	}

	return all[len(all)-1], nil
}

func (s *service) Versions(path string) ([]Saved, error) {
	meta, err := runctx.ReadMeta(s.p.Root)
	if err != nil {
		return nil, err
	}

	entry, ok := meta.Entry(path)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, path)
	}

	out := make([]Saved, 0, len(entry.Versions))
	for _, v := range entry.Versions {
		saved, err := toSaved(path, v)
		if err != nil {
			return nil, err
		}
		out = append(out, saved)
	}

	return out, nil
}

func (s *service) Read(path string, version int) (string, error) {
	if version == 0 {
		return s.p.Root.ReadFile(path)
	}

	all, err := s.Versions(path)
	if err != nil {
		return "", err
	}

	for _, v := range all {
		if v.Version == version {
			return s.p.Root.ReadFile(v.Snapshot)
		}
	}

	return "", fmt.Errorf("%w: %s v%d", ErrNotFound, path, version)
}

func (s *service) GetVersionInfo(key versionkey.Key) (VersionInfo, error) {
	path, num, err := addressOf(key)
	if err != nil {
		return nil, err
	}

	if num == 0 {
		return s.Head(path)
	}

	all, err := s.Versions(path)
	if err != nil {
		return nil, err
	}

	for _, v := range all {
		if v.Version == num {
			return v, nil
		}
	}

	return nil, fmt.Errorf("%w: %s v%d", ErrNotFound, path, num)
}

func (s *service) SaveVersionInfo(key versionkey.Key, info VersionInfo) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	path, num, err := addressOf(key)
	if err != nil {
		return err
	}

	meta, err := runctx.ReadMeta(s.p.Root)
	if err != nil {
		return err
	}

	entry, ok := meta.Entry(path)
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, path)
	}

	if num == 0 {
		num = entry.Head
	}

	for i := range entry.Versions {
		if entry.Versions[i].Version == num {
			entry.Versions[i].Created = info.GetCreateTime()
			meta.Upsert(entry)

			return runctx.WriteMeta(s.p.Root, meta)
		}
	}

	return fmt.Errorf("%w: %s v%d", ErrNotFound, path, num)
}

func (s *service) Meta() (runctx.Meta, error) {
	return runctx.ReadMeta(s.p.Root)
}

func buildKey(kind string, step string, num int) (versionkey.Key, error) {
	data := map[string]string{versionkey.KeyVersion: strconv.Itoa(num)}
	if kind != "" {
		data[versionkey.KeyKind] = kind
	}
	if step != "" {
		data[versionkey.KeyStep] = step
	}

	return versionkey.New(data)
}

func addressOf(key versionkey.Key) (string, int, error) {
	path, ok := versionkey.Get(key, versionkey.KeyPath)
	if !ok || path == "" {
		return "", 0, fmt.Errorf("version: key has no path: %w", versionkey.ErrInvalidKey)
	}

	raw, ok := versionkey.Get(key, versionkey.KeyVersion)
	if !ok || raw == "" {
		return path, 0, nil
	}

	num, err := strconv.Atoi(raw)
	if err != nil {
		return "", 0, fmt.Errorf("version: bad version %q: %w", raw, versionkey.ErrInvalidKey)
	}

	return path, num, nil
}

func toSaved(path string, v runctx.VersionEntry) (Saved, error) {
	key, err := versionkey.Parse(v.Key)
	if err != nil {
		return Saved{}, err
	}

	meta, err := versionkey.Parse(v.Meta)
	if err != nil {
		return Saved{}, err
	}

	return Saved{
		Path:     path,
		Version:  v.Version,
		Key:      key,
		Meta:     meta,
		Checksum: v.Checksum,
		Snapshot: v.Snapshot,
		Created:  v.Created,
	}, nil
}

func parentDirs(name string) []string {
	parts := strings.Split(name, "/")
	dirs := make([]string, 0, len(parts))
	for i := 1; i < len(parts); i++ {
		dirs = append(dirs, strings.Join(parts[:i], "/"))
	}

	return dirs
}
