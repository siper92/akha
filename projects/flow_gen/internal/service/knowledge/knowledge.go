package knowledge

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/version"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
	"github.com/siper92/akha/projects/flow_gen/internal/versionkey"
)

type RunMeta struct {
	ID     int64
	Name   string
	Status string
	Error  string
	Start  time.Time
	End    *time.Time
}

type StepData struct {
	StepID   string
	MD       string
	Input    string
	Output   string
	Params   map[string]string
	Meta     versionkey.Key
	Versions []version.Saved
}

type Run struct {
	Meta  RunMeta
	Steps []StepData
}

type Service interface {
	FlowID() string
	Get(stepID string) (StepData, error)
	Runs() ([]Run, error)
}

type Params struct {
	FlowID   string
	Root     vfs.FSService
	Repo     db.Repository
	Versions version.Service
	Layout   runctx.Layout
}

type service struct {
	p Params
}

var _ Service = (*service)(nil)

func New(p Params) (Service, error) {
	if p.Versions == nil {
		return nil, errors.New("knowledge: versions service is required")
	}

	return &service{p: p}, nil
}

func (s *service) FlowID() string {
	return s.p.FlowID
}

func (s *service) Get(stepID string) (StepData, error) {
	meta, err := s.p.Versions.Meta()
	if err != nil {
		return StepData{}, err
	}

	out := StepData{StepID: stepID, Params: map[string]string{}}
	for _, kind := range []string{"def", "input", "output"} {
		entry, ok := meta.Find(stepID, kind)
		if !ok {
			continue
		}

		content, err := s.p.Versions.Read(entry.Path, 0)
		if err != nil {
			return StepData{}, fmt.Errorf("knowledge: read %s: %w", entry.Path, err)
		}

		saved, err := s.p.Versions.Versions(entry.Path)
		if err != nil {
			return StepData{}, err
		}
		out.Versions = append(out.Versions, saved...)

		switch kind {
		case "def":
			out.MD = content
		case "input":
			out.Input = content
		case "output":
			out.Output = content
		}

		if len(saved) > 0 {
			head := saved[len(saved)-1]
			out.Meta = head.Meta
			for k, v := range head.Key.GetData() {
				out.Params[k] = v
			}
		}
	}

	return out, nil
}

func (s *service) Runs() ([]Run, error) {
	if s.p.Repo == nil {
		return nil, nil
	}

	ctx := context.Background()
	rows, err := s.p.Repo.Queries().ListFlowRuns(ctx)
	if err != nil {
		return nil, fmt.Errorf("knowledge: list runs: %w", err)
	}

	out := make([]Run, 0, len(rows))
	for _, row := range rows {
		run := Run{Meta: RunMeta{
			ID:     row.ID,
			Name:   row.Name,
			Status: row.Status,
			Error:  row.Error,
			Start:  row.StartTime,
		}}
		if row.EndTime.Valid {
			end := row.EndTime.Time
			run.Meta.End = &end
		}

		steps, err := s.p.Repo.Steps(ctx, row.ID)
		if err != nil {
			return nil, err
		}

		for _, st := range steps {
			data, err := s.Get(st.StepID)
			if err != nil {
				return nil, err
			}
			run.Steps = append(run.Steps, data)
		}

		out = append(out, run)
	}

	return out, nil
}
