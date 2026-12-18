package sourcemap

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

const latestToken = "latest"

type SourceMap struct {
	Module    string
	Generated time.Time
	Files     []File
	Text      string
}

type Service interface {
	GenerateSourceMap() (SourceMap, error)
	GetSourceMap() (SourceMap, error)
}

type service struct {
	cfg *utils.Config
}

var _ Service = (*service)(nil)

func New(cfg *utils.Config) (Service, error) {
	if cfg == nil {
		return nil, fmt.Errorf("sourcemap: config is required")
	}

	return &service{cfg: cfg}, nil
}

func (s *service) GenerateSourceMap() (SourceMap, error) {
	ctx := context.Background()
	files, err := NewParser().Parse(ctx, s.cfg.SourceMapRoot, Options{WithPrivate: s.cfg.SourceMapPrivate})
	if err != nil {
		return SourceMap{}, err
	}

	data, err := NewEncoder().Encode(ctx, files)
	if err != nil {
		return SourceMap{}, err
	}

	now := time.Now()
	if err := s.write(data, now); err != nil {
		return SourceMap{}, err
	}

	out := SourceMap{Generated: now, Text: string(data), Files: make([]File, 0, len(files))}
	for _, f := range files {
		out.Files = append(out.Files, *f)
	}
	if len(files) > 0 {
		out.Module = files[0].Module
	}

	return out, nil
}

func (s *service) GetSourceMap() (SourceMap, error) {
	data, err := os.ReadFile(s.cfg.SourceMapPath)
	if errors.Is(err, fs.ErrNotExist) {
		return s.GenerateSourceMap()
	}
	if err != nil {
		return SourceMap{}, fmt.Errorf("sourcemap: read: %w", err)
	}

	out := SourceMap{Text: string(data), Module: moduleOf(string(data))}
	if info, err := os.Stat(s.cfg.SourceMapPath); err == nil {
		out.Generated = info.ModTime()
	}

	return out, nil
}

func (s *service) write(data []byte, now time.Time) error {
	dir := filepath.Dir(s.cfg.SourceMapPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("sourcemap: create dir: %w", err)
	}

	base := filepath.Base(s.cfg.SourceMapPath)
	if strings.Contains(base, latestToken) {
		dated := strings.Replace(base, latestToken, now.Format("20060102_150405"), 1)
		if err := os.WriteFile(filepath.Join(dir, dated), data, 0o644); err != nil {
			return fmt.Errorf("sourcemap: write: %w", err)
		}
	}

	if err := os.WriteFile(s.cfg.SourceMapPath, data, 0o644); err != nil {
		return fmt.Errorf("sourcemap: write: %w", err)
	}

	return nil
}

func moduleOf(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if rest, ok := strings.CutPrefix(line, "module: "); ok {
			return strings.TrimSpace(rest)
		}
	}

	return ""
}
