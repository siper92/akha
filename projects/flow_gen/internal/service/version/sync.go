package version

import (
	"context"
	"errors"
	"fmt"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

func writeFile(root vfs.FSService, name string, content string) error {
	for _, dir := range parentDirs(name) {
		exists, err := root.Exists(dir)
		if err != nil {
			return fmt.Errorf("version: check dir %s: %w", dir, err)
		}

		if exists {
			continue
		}

		if err := root.CreateDir(dir); err != nil {
			return fmt.Errorf("version: create dir %s: %w", dir, err)
		}
	}

	if err := root.WriteFile(name, content); err != nil {
		return fmt.Errorf("version: write %s: %w", name, err)
	}

	return nil
}

func (s *service) Reconcile() error {
	if s.p.Store == nil {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	meta, err := runctx.ReadMeta(s.p.Root)
	if err != nil {
		return err
	}

	ctx := context.Background()
	for _, f := range meta.Files {
		for _, v := range f.Versions {
			latest := int64(0)
			row, err := s.p.Store.LatestFileVersion(ctx, f.Path)
			switch {
			case err == nil:
				latest = row.Version
			case !errors.Is(err, db.ErrNotFound):
				return fmt.Errorf("version: reconcile %s: %w", f.Path, err)
			}

			if latest >= int64(v.Version) {
				continue
			}

			if _, err := s.p.Store.SaveFileVersion(ctx, db.FileVersionInput{
				RunContextID: s.p.RunContextID,
				Path:         f.Path,
				Step:         f.Step,
				Kind:         f.Kind,
				Key:          v.Key,
				Meta:         v.Meta,
				Checksum:     v.Checksum,
				Snapshot:     v.Snapshot,
			}); err != nil {
				return fmt.Errorf("version: reconcile %s v%d: %w", f.Path, v.Version, err)
			}
		}
	}

	return nil
}
