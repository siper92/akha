package site_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/flow/site"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/metrics"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

const testRunID int64 = 1

const testInput = "build a one page site for a local bakery with a menu and a contact form"

var _ ai.Client = (*fakeAI)(nil)

type fakeAI struct {
	mu   sync.Mutex
	plan string
	reqs []ai.Request
}

func newFakeAI(t *testing.T) *fakeAI {
	t.Helper()

	raw, err := json.Marshal(flow.TaskPlan{
		Stories: []flow.TaskStory{
			{
				StoryName:       "landing",
				StoryDefinition: "a landing page for the bakery",
				StoryAim:        "visitors see the bakery and its menu",
				Tasks: []flow.TaskItem{
					{TaskName: "index", TaskDefinition: "create index.html with a menu section"},
					{TaskName: "contact", TaskDefinition: "add a contact form to index.html"},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal plan: %v", err)
	}

	return &fakeAI{plan: string(raw)}
}

func (f *fakeAI) Run(_ context.Context, req ai.Request) (ai.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.reqs = append(f.reqs, req)
	text := "answer for: " + req.Prompt
	if req.Format != nil {
		text = f.plan
	}

	return ai.Response{Text: text, Model: "fake", Rounds: 1}, nil
}

func (f *fakeAI) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return len(f.reqs)
}

var _ metrics.Service = (*nopMetrics)(nil)

type nopMetrics struct{}

func (nopMetrics) AI(metrics.Scope, ai.Response) {}

func (nopMetrics) Task(context.Context, metrics.Scope, ai.Response, time.Duration) error {
	return nil
}

func (nopMetrics) Step(context.Context, string, time.Duration) error { return nil }

func (nopMetrics) Flow(context.Context, time.Duration) error { return nil }

var _ db.Store = (*memStore)(nil)

type memStore struct {
	mu       sync.Mutex
	nextID   int64
	stories  []db_sdk.FlowStory
	tasks    map[int64][]db_sdk.FlowTask
	started  map[int64]bool
	finished map[int64]error
}

func newMemStore() *memStore {
	return &memStore{
		tasks:    map[int64][]db_sdk.FlowTask{},
		started:  map[int64]bool{},
		finished: map[int64]error{},
	}
}

func (m *memStore) id() int64 {
	m.nextID++
	return m.nextID
}

func (m *memStore) CreateRun(_ context.Context, name string) (db_sdk.FlowRun, error) {
	return db_sdk.FlowRun{ID: testRunID, Name: name, StartTime: time.Now()}, nil
}

func (m *memStore) Run(_ context.Context, name string) (db_sdk.FlowRun, error) {
	return db_sdk.FlowRun{ID: testRunID, Name: name, StartTime: time.Now()}, nil
}

func (m *memStore) ReopenRun(context.Context, int64) error { return nil }

func (m *memStore) FinishRun(context.Context, int64, error) error { return nil }

func (m *memStore) StartStep(context.Context, int64, string, string, string) error { return nil }

func (m *memStore) FinishStep(context.Context, int64, string, error) error { return nil }

func (m *memStore) Steps(context.Context, int64) ([]db_sdk.FlowStep, error) { return nil, nil }

func (m *memStore) ReplaceStories(_ context.Context, runID int64, stories []db.Story) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stories = nil
	m.tasks = map[int64][]db_sdk.FlowTask{}
	for i, st := range stories {
		storyID := m.id()
		m.stories = append(m.stories, db_sdk.FlowStory{
			ID:              storyID,
			FlowRunID:       runID,
			Position:        int64(i),
			StoryName:       st.Name,
			StoryDefinition: st.Definition,
			StoryAim:        st.Aim,
		})
		for j, tk := range st.Tasks {
			m.tasks[storyID] = append(m.tasks[storyID], db_sdk.FlowTask{
				ID:             m.id(),
				FlowRunID:      runID,
				StoryID:        storyID,
				Position:       int64(j),
				TaskName:       tk.Name,
				TaskDefinition: tk.Definition,
				TaskStatus:     "pending",
			})
		}
	}
	return nil
}

func (m *memStore) Stories(context.Context, int64) ([]db_sdk.FlowStory, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]db_sdk.FlowStory(nil), m.stories...), nil
}

func (m *memStore) Tasks(_ context.Context, storyID int64) ([]db_sdk.FlowTask, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]db_sdk.FlowTask(nil), m.tasks[storyID]...), nil
}

func (m *memStore) StartTask(_ context.Context, taskID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.started[taskID] = true
	return nil
}

func (m *memStore) FinishTask(_ context.Context, taskID int64, cause error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.finished[taskID] = cause
	return nil
}

func (m *memStore) AddMetric(context.Context, db.Metric) error { return nil }

func (m *memStore) Close() error { return nil }

func (m *memStore) storyCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.stories)
}

func (m *memStore) taskCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	n := 0
	for _, list := range m.tasks {
		n += len(list)
	}
	return n
}

func (m *memStore) finishedCount() (done int, failed int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, cause := range m.finished {
		if cause != nil {
			failed++
			continue
		}
		done++
	}
	return done, failed
}

type stepEnv struct {
	ai    *fakeAI
	store *memStore
	sp    *service.FlowService
	data  *site.BuildData
}

func newStepEnv(t *testing.T) *stepEnv {
	t.Helper()
	env := &stepEnv{
		ai:    newFakeAI(t),
		store: newMemStore(),
		data:  site.NewBuildData(testRunID, testInput),
	}
	env.sp = service.NewFlowService(service.Params{
		AI:      env.ai,
		Output:  vfs.NewMemory(),
		Cache:   vfs.NewMemory(),
		DB:      env.store,
		Metrics: nopMetrics{},
	})
	return env
}

func (e *stepEnv) run(t *testing.T, step site.SiteCreateStep) flow.Result {
	t.Helper()
	res, err := step.Execute(context.Background(), e.sp, e.data)
	if err != nil {
		t.Fatalf("step %s: %v", step.ID(), err)
	}
	return res
}

func (e *stepEnv) runUntil(t *testing.T, steps ...site.SiteCreateStep) flow.Result {
	t.Helper()
	var res flow.Result
	for _, step := range steps {
		res = e.run(t, step)
	}
	return res
}
