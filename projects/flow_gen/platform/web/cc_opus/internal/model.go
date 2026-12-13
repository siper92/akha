package internal

import (
	"errors"
	"fmt"
	"path"
	"strings"
	"time"
)

// Domain types — what a flow run folder + gen.db + metrics.jsonl describe.

// ErrNotFound is returned by a Source for unknown runs, steps or files.
var ErrNotFound = errors.New("not found")

// Source reads flow runs. DemoSource is hardcoded; a real one reads --env.
type Source interface {
	Runs() ([]RunSummary, error)
	Run(id string) (*RunDetail, error)
	Step(runID, step string) (*StepDetail, error)
	File(runID, path string) (*FileDoc, error)
}

// =============================================================================
// Status
// =============================================================================

// Status of a run, step, story or task.
type Status string

const (
	StatusPending Status = "pending"
	StatusRunning Status = "running"
	StatusDone    Status = "done"
	StatusFailed  Status = "failed"
	StatusSkipped Status = "skipped"
)

func (s Status) Label() string {
	if s == "" {
		return "Pending"
	}
	return capitalize(string(s))
}

func (s Status) Live() bool { return s == StatusRunning }

// Badge returns the tailwind classes for a status pill.
func (s Status) Badge() string {
	switch s {
	case StatusRunning:
		return "bg-run-soft text-run ring-run/30"
	case StatusDone:
		return "bg-ok-soft text-ok ring-ok/30"
	case StatusFailed:
		return "bg-fail-soft text-fail ring-fail/30"
	case StatusSkipped:
		return "bg-surface-sunken text-ink-faint ring-line"
	default:
		return "bg-wait-soft text-wait ring-wait/30"
	}
}

// Dot returns the solid fill class for dots, bars and progress.
func (s Status) Dot() string {
	switch s {
	case StatusRunning:
		return "bg-run"
	case StatusDone:
		return "bg-ok"
	case StatusFailed:
		return "bg-fail"
	default:
		return "bg-line-strong"
	}
}

// StatusCount is a status with a number of items in it.
type StatusCount struct {
	Status Status
	N      int
}

// =============================================================================
// Usage
// =============================================================================

// Usage aggregates AI usage: tokens, requests, cost and time.
type Usage struct {
	Model           string
	Requests        int
	InputTokens     int
	OutputTokens    int
	CacheReadTokens int
	CostUSD         float64
	Duration        time.Duration
}

func (u Usage) TotalTokens() int { return u.InputTokens + u.OutputTokens }

func (u Usage) Add(o Usage) Usage {
	switch {
	case u.Model == "":
		u.Model = o.Model
	case o.Model != "" && o.Model != u.Model:
		u.Model = "mixed"
	}
	u.Requests += o.Requests
	u.InputTokens += o.InputTokens
	u.OutputTokens += o.OutputTokens
	u.CacheReadTokens += o.CacheReadTokens
	u.CostUSD += o.CostUSD
	u.Duration += o.Duration
	return u
}

// Stats renders usage as stat cards.
func (u Usage) Stats() []Stat {
	model := u.Model
	if model == "" {
		model = "—"
	}
	return []Stat{
		{Label: "Cost", Value: fmtUSD(u.CostUSD)},
		{Label: "Duration", Value: fmtDuration(u.Duration)},
		{Label: "Requests", Value: fmtInt(u.Requests)},
		{Label: "Input tokens", Value: fmtCompact(u.InputTokens), Hint: fmtCompact(u.CacheReadTokens) + " from cache"},
		{Label: "Output tokens", Value: fmtCompact(u.OutputTokens)},
		{Label: "Model", Value: model},
	}
}

// =============================================================================
// Run
// =============================================================================

// RunSummary is one run_id_<N> folder as listed on the home page.
type RunSummary struct {
	ID         string
	Dir        string
	Title      string // first line of exec/flow_input
	StartedAt  time.Time
	UpdatedAt  time.Time
	Status     Status
	LastStep   StepRef
	StepsDone  int
	StepsTotal int
	Usage      Usage
}

func (r RunSummary) Href() string { return "/flow/" + r.ID }

func (r RunSummary) Progress() int { return pct(r.StepsDone, r.StepsTotal) }

// RunDetail is everything the flow page shows about a run.
type RunDetail struct {
	RunSummary
	Input      string // exec/flow_input
	Executions []Execution
	Steps      []StepSummary
	Prompts    []FileRef // prompts/<n>.<step>/<step>.md
	Files      []FileRef // gen.db, metrics.jsonl, .env.conf, flow_input
	Config     []KV
}

// Execution is one exec/<timestamp> folder; a restart creates a new one.
type Execution struct {
	Stamp     string
	StartedAt time.Time
	Status    Status
	Note      string
}

// KV is a config key/value pair.
type KV struct {
	Key   string
	Value string
}

// =============================================================================
// Step
// =============================================================================

// StepRef identifies a step: prompts/<Index>.<Name>.
type StepRef struct {
	Index int
	Name  string
}

func (s StepRef) Dir() string { return fmt.Sprintf("%d.%s", s.Index, s.Name) }

func (s StepRef) Title() string {
	if s.Name == "" {
		return "—"
	}
	return capitalize(s.Name)
}

func (s StepRef) Purpose() string {
	switch s.Name {
	case "clarify":
		return "Resolve ambiguity in the flow input before any planning."
	case "plan":
		return "Turn the clarified request into an architecture and story plan."
	case "tasks":
		return "Break stories into small, verifiable implementation tasks."
	case "implement":
		return "Execute every task, one AI request per task."
	}
	return ""
}

// StepSummary is a step as shown in lists and the pipeline rail.
type StepSummary struct {
	StepRef
	RunID      string
	Status     Status
	StartedAt  time.Time
	Usage      Usage
	StoryCount int
	TaskCount  int
}

func (s StepSummary) Href() string        { return "/flow/" + s.RunID + "/step/" + s.Name }
func (s StepSummary) StoriesHref() string { return s.Href() + "/stories" }
func (s StepSummary) TasksHref() string   { return s.Href() + "/tasks" }
func (s StepSummary) MetricsHref() string { return s.Href() + "/metrics" }

// HasWork reports whether the step fans out into stories and tasks.
func (s StepSummary) HasWork() bool { return s.Name == "implement" }

// StepDetail is everything known about one step.
type StepDetail struct {
	StepSummary
	Error   string
	Prompt  FileRef
	Input   FileDoc
	Output  FileDoc
	Stories []Story
	Events  []MetricEvent
}

func (d *StepDetail) Tabs(active StepTab) []TabLink {
	tabs := []TabLink{{Label: "Overview", Href: d.Href(), Active: active == TabOverview}}
	if d.HasWork() {
		tabs = append(tabs,
			TabLink{Label: "Stories", Href: d.StoriesHref(), Active: active == TabStories, Count: d.StoryCount},
			TabLink{Label: "Tasks", Href: d.TasksHref(), Active: active == TabTasks, Count: d.TaskCount},
		)
	}
	return append(tabs, TabLink{Label: "Metrics", Href: d.MetricsHref(), Active: active == TabMetrics, Count: len(d.Events)})
}

func (d *StepDetail) AllTasks() []Task {
	var out []Task
	for _, s := range d.Stories {
		out = append(out, s.Tasks...)
	}
	return out
}

func (d *StepDetail) StatusCounts() []StatusCount {
	order := []Status{StatusDone, StatusRunning, StatusPending, StatusFailed}
	n := map[Status]int{}
	for _, t := range d.AllTasks() {
		n[t.Status]++
	}
	out := make([]StatusCount, 0, len(order))
	for _, s := range order {
		out = append(out, StatusCount{Status: s, N: n[s]})
	}
	return out
}

func (d *StepDetail) TokenBars() []MetricBar {
	u := d.Usage
	top := maxInt(u.InputTokens, u.OutputTokens, u.CacheReadTokens)
	return []MetricBar{
		{Label: "Input", Value: fmtInt(u.InputTokens), Pct: pct(u.InputTokens, top), Tone: "bg-run"},
		{Label: "Cache read", Value: fmtInt(u.CacheReadTokens), Pct: pct(u.CacheReadTokens, top), Tone: "bg-accent"},
		{Label: "Output", Value: fmtInt(u.OutputTokens), Pct: pct(u.OutputTokens, top), Tone: "bg-ok"},
	}
}

func (d *StepDetail) TaskBars() []MetricBar {
	tasks := d.AllTasks()
	top := 0
	for _, t := range tasks {
		top = maxInt(top, t.Usage.TotalTokens())
	}
	out := make([]MetricBar, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, MetricBar{
			Label: t.Code(),
			Sub:   t.Title,
			Value: fmtCompact(t.Usage.TotalTokens()) + " · " + fmtUSD(t.Usage.CostUSD),
			Pct:   pct(t.Usage.TotalTokens(), top),
			Tone:  t.Status.Dot(),
			Href:  t.Output.Href(),
		})
	}
	return out
}

// =============================================================================
// Metrics
// =============================================================================

// MetricEvent is one line of metrics.jsonl.
type MetricEvent struct {
	Time  time.Time
	Step  string
	Scope string // task id, empty for step level
	Name  string
	Value float64
	Unit  string // tok | usd | s | ""
}

func (e MetricEvent) ValueLabel() string {
	switch e.Unit {
	case "":
		return "—"
	case "usd":
		return fmt.Sprintf("$%.4f", e.Value)
	case "s":
		return fmtDuration(time.Duration(e.Value * float64(time.Second)))
	case "tok":
		return fmtInt(int(e.Value)) + " tok"
	}
	return fmt.Sprintf("%g %s", e.Value, e.Unit)
}

func (e MetricEvent) JSON() string {
	return fmt.Sprintf(`{"ts":%q,"step":%q,"scope":%q,"name":%q,"value":%g,"unit":%q}`,
		e.Time.Format(time.RFC3339), e.Step, e.Scope, e.Name, e.Value, e.Unit)
}

// =============================================================================
// Stories & tasks
// =============================================================================

// Story is a group of tasks produced by the tasks step.
type Story struct {
	Num     int
	Title   string
	Summary string
	Tasks   []Task
}

func (s Story) Code() string { return fmt.Sprintf("S%d", s.Num) }

func (s Story) Done() int {
	n := 0
	for _, t := range s.Tasks {
		if t.Status == StatusDone {
			n++
		}
	}
	return n
}

func (s Story) Progress() int { return pct(s.Done(), len(s.Tasks)) }

func (s Story) Status() Status {
	done, pending := 0, 0
	for _, t := range s.Tasks {
		switch t.Status {
		case StatusFailed:
			return StatusFailed
		case StatusRunning:
			return StatusRunning
		case StatusDone:
			done++
		default:
			pending++
		}
	}
	switch {
	case done == len(s.Tasks):
		return StatusDone
	case pending == len(s.Tasks):
		return StatusPending
	}
	return StatusRunning
}

func (s Story) Usage() Usage {
	var u Usage
	for _, t := range s.Tasks {
		u = u.Add(t.Usage)
	}
	return u
}

// Task is a unit of work executed by the implement step.
type Task struct {
	RunID    string
	Story    int
	Num      int
	Title    string
	Summary  string
	Status   Status
	Criteria []string
	Usage    Usage
	Input    FileRef
	Output   FileRef
}

func (t Task) ID() string   { return fmt.Sprintf("story_%d_task_%d", t.Story, t.Num) }
func (t Task) Code() string { return fmt.Sprintf("S%d·T%d", t.Story, t.Num) }

// =============================================================================
// Files
// =============================================================================

// FileKind classifies files in a run folder.
type FileKind string

const (
	KindPrompt FileKind = "prompt"
	KindInput  FileKind = "input"
	KindOutput FileKind = "output"
	KindData   FileKind = "data"
	KindConfig FileKind = "config"
)

func (k FileKind) Short() string {
	switch k {
	case KindPrompt:
		return "pr"
	case KindInput:
		return "in"
	case KindOutput:
		return "out"
	case KindConfig:
		return "cfg"
	}
	return "db"
}

func (k FileKind) Chip() string {
	switch k {
	case KindPrompt:
		return "bg-accent-soft text-accent"
	case KindInput:
		return "bg-run-soft text-run"
	case KindOutput:
		return "bg-ok-soft text-ok"
	case KindConfig:
		return "bg-wait-soft text-wait"
	}
	return "bg-surface-sunken text-ink-muted"
}

// FileRef points to a file inside a run folder (Path is relative to it).
type FileRef struct {
	RunID string
	Path  string
	Label string
	Kind  FileKind
}

func newFileRef(runID, p string) FileRef {
	kind := KindData
	switch {
	case strings.HasPrefix(p, "prompts/"):
		kind = KindPrompt
	case strings.HasSuffix(p, "_input.md"), strings.HasSuffix(p, "flow_input"):
		kind = KindInput
	case strings.Contains(p, "_output."):
		kind = KindOutput
	case strings.HasSuffix(p, ".conf"):
		kind = KindConfig
	}
	return FileRef{RunID: runID, Path: p, Label: path.Base(p), Kind: kind}
}

func (f FileRef) Href() string {
	if f.Path == "" {
		return ""
	}
	return "/flow/" + f.RunID + "/file/" + f.Path
}

func (f FileRef) Name() string { return path.Base(f.Path) }

// FileDoc is a file with its content.
type FileDoc struct {
	FileRef
	Content string
}

// Line is a numbered line of a file.
type Line struct {
	N    int
	Text string
}

func (f FileDoc) Lines() []Line {
	parts := strings.Split(strings.TrimRight(f.Content, "\n"), "\n")
	out := make([]Line, len(parts))
	for i, p := range parts {
		out[i] = Line{N: i + 1, Text: p}
	}
	return out
}

func (f FileDoc) Size() string {
	n := len(f.Content)
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f KB", float64(n)/1024)
}
