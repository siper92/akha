package internal

import (
	"fmt"
	"path"
	"sort"
	"strings"
	"time"
)

// Demo data — hardcoded runs mirroring the run_id_<N> folder layout.

var stepRefs = []StepRef{{1, "clarify"}, {2, "plan"}, {3, "tasks"}, {4, "implement"}}

// DemoSource serves hardcoded runs.
type DemoSource struct {
	envDir string
	runs   map[string]*RunDetail
	steps  map[string]map[string]*StepDetail
	files  map[string]map[string]string
}

func (d *DemoSource) Runs() ([]RunSummary, error) {
	out := make([]RunSummary, 0, len(d.runs))
	for _, r := range d.runs {
		out = append(out, r.RunSummary)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt.After(out[j].StartedAt) })
	return out, nil
}

func (d *DemoSource) Run(id string) (*RunDetail, error) {
	r, ok := d.runs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (d *DemoSource) Step(runID, name string) (*StepDetail, error) {
	s, ok := d.steps[runID][name]
	if !ok {
		return nil, ErrNotFound
	}
	return s, nil
}

func (d *DemoSource) File(runID, p string) (*FileDoc, error) {
	content, ok := d.files[runID][p]
	if !ok {
		return nil, ErrNotFound
	}
	return &FileDoc{FileRef: newFileRef(runID, p), Content: content}, nil
}

type stepSpec struct {
	status Status
	offset time.Duration
	usage  Usage
}

type runSpec struct {
	id      string
	title   string
	input   string
	start   time.Time
	status  Status
	failure string
	execs   []Execution
	steps   [4]stepSpec
	stories []Story
}

func use(model string, req, in, out, cache int, cost float64, d time.Duration) Usage {
	return Usage{Model: model, Requests: req, InputTokens: in, OutputTokens: out, CacheReadTokens: cache, CostUSD: cost, Duration: d}
}

func NewDemoSource(envDir string) *DemoSource {
	d := &DemoSource{
		envDir: envDir,
		runs:   map[string]*RunDetail{},
		steps:  map[string]map[string]*StepDetail{},
		files:  map[string]map[string]string{},
	}

	const opus, sonnet = "claude-opus-5-5", "claude-sonnet-5-5"
	base := time.Date(2026, 12, 12, 13, 4, 40, 0, time.UTC)
	sec := time.Second

	d.add(runSpec{
		id:     "run_id_1",
		title:  "Build a CLI todo app with SQLite persistence",
		input:  "Build a CLI todo app with SQLite persistence.\n\n- commands: add, list, done, rm\n- store todos in ~/.todo/todo.db\n- go, cobra, modernc.org/sqlite\n- table output for list, --json flag\n",
		start:  base,
		status: StatusRunning,
		execs:  []Execution{{Stamp: "2026_12_12_13_04_40", StartedAt: base, Status: StatusRunning, Note: "initial run"}},
		steps: [4]stepSpec{
			{StatusDone, 0, use(sonnet, 3, 4210, 1380, 0, 0.03, 41*sec)},
			{StatusDone, 45 * sec, use(opus, 2, 9870, 4120, 3900, 0.21, 132*sec)},
			{StatusDone, 180 * sec, use(opus, 1, 12400, 3050, 9800, 0.17, 88*sec)},
			{StatusRunning, 280 * sec, Usage{}},
		},
		stories: []Story{
			{Num: 1, Title: "Persistence layer", Summary: "SQLite schema, migrations and a typed todo store.", Tasks: []Task{
				{Num: 1, Title: "Schema and migrations", Summary: "Create the todos table and an embedded migration runner.", Status: StatusDone,
					Criteria: []string{"todos table with id, title, done, created_at", "migrations run idempotently on open"},
					Usage:    use(opus, 2, 8120, 2410, 6100, 0.14, 71*sec)},
				{Num: 2, Title: "Todo store", Summary: "CRUD methods over the todos table.", Status: StatusDone,
					Criteria: []string{"Add, List, MarkDone, Remove", "errors wrap sql errors with context"},
					Usage:    use(opus, 3, 10340, 3920, 7400, 0.22, 104*sec)},
				{Num: 3, Title: "Store tests", Summary: "Table tests against an in-memory database.", Status: StatusRunning,
					Criteria: []string{"each store method covered", "uses :memory: database"},
					Usage:    use(opus, 1, 6200, 880, 5100, 0.06, 22*sec)},
			}},
			{Num: 2, Title: "CLI commands", Summary: "Cobra commands wired to the store.", Tasks: []Task{
				{Num: 1, Title: "Root command and config", Summary: "Root cobra command, db path flag.", Status: StatusPending,
					Criteria: []string{"--db flag defaults to ~/.todo/todo.db"}},
				{Num: 2, Title: "add / list / done / rm", Summary: "Subcommands with table and --json output.", Status: StatusPending,
					Criteria: []string{"list prints an aligned table", "--json prints an array"}},
			}},
		},
	})

	start2 := base.Add(-26 * time.Hour)
	d.add(runSpec{
		id:     "run_id_2",
		title:  "Generate a REST API for a bookmarks service",
		input:  "Generate a REST API for a bookmarks service.\n\n- CRUD for bookmarks and tags\n- gin, sqlite\n- pagination on list endpoints\n",
		start:  start2,
		status: StatusDone,
		execs: []Execution{
			{Stamp: "2026_12_11_11_04_40", StartedAt: start2, Status: StatusFailed, Note: "provider returned 429 during plan; restarted"},
			{Stamp: "2026_12_11_11_19_02", StartedAt: start2.Add(862 * sec), Status: StatusDone, Note: "resumed from plan"},
		},
		steps: [4]stepSpec{
			{StatusDone, 0, use(sonnet, 2, 3120, 990, 0, 0.02, 29*sec)},
			{StatusDone, 862 * sec, use(opus, 2, 8400, 3700, 2900, 0.18, 117*sec)},
			{StatusDone, 990 * sec, use(opus, 1, 11020, 2800, 8800, 0.15, 75*sec)},
			{StatusDone, 1070 * sec, Usage{}},
		},
		stories: []Story{
			{Num: 1, Title: "Bookmarks resource", Summary: "Model, store and handlers for bookmarks.", Tasks: []Task{
				{Num: 1, Title: "Bookmark store", Status: StatusDone, Criteria: []string{"CRUD + paginated list"},
					Usage: use(opus, 2, 9100, 3100, 7000, 0.17, 88*sec)},
				{Num: 2, Title: "Bookmark handlers", Status: StatusDone, Criteria: []string{"GET/POST/PUT/DELETE /bookmarks", "page & size query params"},
					Usage: use(opus, 2, 9800, 3600, 7700, 0.19, 96*sec)},
			}},
			{Num: 2, Title: "Tags", Summary: "Tag bookmarks and filter by tag.", Tasks: []Task{
				{Num: 1, Title: "Tag schema and store", Status: StatusDone, Criteria: []string{"many-to-many join table"},
					Usage: use(opus, 1, 7300, 2200, 5800, 0.11, 61*sec)},
				{Num: 2, Title: "Filter bookmarks by tag", Status: StatusDone, Criteria: []string{"GET /bookmarks?tag=go"},
					Usage: use(opus, 1, 6900, 1700, 5600, 0.09, 49*sec)},
			}},
		},
	})

	start3 := base.Add(-3 * time.Hour)
	d.add(runSpec{
		id:      "run_id_3",
		title:   "Migrate the billing worker to the new queue",
		input:   "Migrate the billing worker to the new queue.\n\n- replace the polling loop with queue consumers\n- keep at-least-once semantics\n",
		start:   start3,
		status:  StatusFailed,
		failure: "plan: response exceeded max_tokens (8192) after 2 retries — output truncated",
		execs:   []Execution{{Stamp: "2026_12_12_10_04_40", StartedAt: start3, Status: StatusFailed, Note: "plan step failed"}},
		steps: [4]stepSpec{
			{StatusDone, 0, use(sonnet, 4, 5300, 1900, 0, 0.04, 58*sec)},
			{StatusFailed, 62 * sec, use(opus, 3, 15800, 8192, 6100, 0.41, 254*sec)},
			{StatusPending, 0, Usage{}},
			{StatusPending, 0, Usage{}},
		},
	})

	return d
}

func (d *DemoSource) add(s runSpec) {
	stamp := s.execs[len(s.execs)-1].Stamp
	execDir := "exec/" + stamp

	files := map[string]string{
		"exec/flow_input": s.input,
		"gen.db":          "SQLite database (binary) — steps, tasks and metrics tables.\nOpen with: sqlite3 gen.db\n",
		".env.conf":       demoEnvConf,
	}
	run := &RunDetail{
		RunSummary: RunSummary{
			ID: s.id, Dir: path.Join(d.envDir, s.id), Title: s.title,
			StartedAt: s.start, UpdatedAt: s.start, Status: s.status, StepsTotal: len(stepRefs),
		},
		Input:      s.input,
		Executions: s.execs,
		Config:     demoConfig,
	}
	steps := make(map[string]*StepDetail, len(stepRefs))
	var events []MetricEvent

	for i, ref := range stepRefs {
		sp := s.steps[i]
		started := s.start.Add(sp.offset)
		sum := StepSummary{StepRef: ref, RunID: s.id, Status: sp.status, Usage: sp.usage}
		if sp.status != StatusPending {
			sum.StartedAt = started
		}

		promptPath := "prompts/" + ref.Dir() + "/" + ref.Name + ".md"
		files[promptPath] = demoPrompts[ref.Name]
		run.Prompts = append(run.Prompts, newFileRef(s.id, promptPath))
		detail := &StepDetail{Prompt: newFileRef(s.id, promptPath)}

		var stepEvents []MetricEvent
		if sp.status != StatusPending {
			stepEvents = append(stepEvents, MetricEvent{Time: started, Step: ref.Name, Name: "step.started"})
		}

		switch {
		case ref.Name == "implement" && sp.status != StatusPending:
			detail.Stories = s.stories
			at := started
			for si := range detail.Stories {
				st := &detail.Stories[si]
				for ti := range st.Tasks {
					t := &st.Tasks[ti]
					t.RunID, t.Story = s.id, st.Num
					sum.TaskCount++
					if t.Status == StatusPending {
						continue
					}
					in := execDir + "/implement/" + t.ID() + "_input.md"
					files[in] = demoTaskInput(*t, st.Title)
					t.Input = newFileRef(s.id, in)
					if t.Status != StatusRunning {
						out := execDir + "/implement/" + t.ID() + "_output.md"
						files[out] = demoTaskOutput(*t)
						t.Output = newFileRef(s.id, out)
					}
					sum.Usage = sum.Usage.Add(t.Usage)
					at = at.Add(t.Usage.Duration)
					stepEvents = append(stepEvents,
						MetricEvent{Time: at, Step: ref.Name, Scope: t.ID(), Name: "tokens.input", Value: float64(t.Usage.InputTokens), Unit: "tok"},
						MetricEvent{Time: at, Step: ref.Name, Scope: t.ID(), Name: "tokens.output", Value: float64(t.Usage.OutputTokens), Unit: "tok"},
						MetricEvent{Time: at, Step: ref.Name, Scope: t.ID(), Name: "cost", Value: t.Usage.CostUSD, Unit: "usd"},
					)
				}
			}
			sum.StoryCount = len(detail.Stories)

		case sp.status != StatusPending:
			in := execDir + "/" + ref.Name + "_input.md"
			out := execDir + "/" + ref.Name + "_output.md"
			if ref.Name == "tasks" {
				out = execDir + "/tasks_output.json"
			}
			files[in] = demoStepInput(ref, s.input)
			files[out] = demoStepOutput(ref, s, sp.status)
			detail.Input = FileDoc{FileRef: newFileRef(s.id, in), Content: files[in]}
			detail.Output = FileDoc{FileRef: newFileRef(s.id, out), Content: files[out]}
			at := started.Add(sp.usage.Duration)
			stepEvents = append(stepEvents,
				MetricEvent{Time: at, Step: ref.Name, Name: "tokens.input", Value: float64(sp.usage.InputTokens), Unit: "tok"},
				MetricEvent{Time: at, Step: ref.Name, Name: "tokens.output", Value: float64(sp.usage.OutputTokens), Unit: "tok"},
				MetricEvent{Time: at, Step: ref.Name, Name: "cost", Value: sp.usage.CostUSD, Unit: "usd"},
			)
		}

		switch sp.status {
		case StatusDone:
			stepEvents = append(stepEvents, MetricEvent{Time: started.Add(sum.Usage.Duration), Step: ref.Name, Name: "step.finished", Value: sum.Usage.Duration.Seconds(), Unit: "s"})
		case StatusFailed:
			detail.Error = s.failure
			stepEvents = append(stepEvents, MetricEvent{Time: started.Add(sum.Usage.Duration), Step: ref.Name, Name: "step.failed", Value: sum.Usage.Duration.Seconds(), Unit: "s"})
		}

		detail.StepSummary = sum
		detail.Events = stepEvents
		events = append(events, stepEvents...)
		steps[ref.Name] = detail

		run.Steps = append(run.Steps, sum)
		run.Usage = run.Usage.Add(sum.Usage)
		if sp.status == StatusDone {
			run.StepsDone++
		}
		if sp.status != StatusPending {
			run.LastStep = ref
			if end := started.Add(sum.Usage.Duration); end.After(run.UpdatedAt) {
				run.UpdatedAt = end
			}
		}
	}

	var jsonl strings.Builder
	for _, e := range events {
		jsonl.WriteString(e.JSON())
		jsonl.WriteByte('\n')
	}
	files["metrics.jsonl"] = jsonl.String()

	for _, p := range []string{"exec/flow_input", "gen.db", "metrics.jsonl", ".env.conf"} {
		run.Files = append(run.Files, newFileRef(s.id, p))
	}

	d.runs[s.id] = run
	d.steps[s.id] = steps
	d.files[s.id] = files
}

var demoConfig = []KV{
	{Key: "provider", Value: "anthropic"},
	{Key: "model.default", Value: "claude-opus-5-5"},
	{Key: "model.clarify", Value: "claude-sonnet-5-5"},
	{Key: "max_tokens", Value: "8192"},
	{Key: "retries", Value: "2"},
	{Key: "api_key", Value: "•••• (redacted)"},
}

const demoEnvConf = `# flow run configuration (demo)
PROVIDER=anthropic
MODEL_DEFAULT=claude-opus-5-5
MODEL_CLARIFY=claude-sonnet-5-5
MAX_TOKENS=8192
RETRIES=2
API_KEY=•••• (redacted)
`

var demoPrompts = map[string]string{
	"clarify": `# Clarify

You are a senior engineer reviewing a feature request before work starts.

## Input
{{.FlowInput}}

## Instructions
- List every ambiguity that would change the implementation.
- Propose a default answer for each one.
- Output markdown with a "Questions resolved" section.
`,
	"plan": `# Plan

Using the clarified request, produce an implementation plan.

## Input
{{.Clarify}}

## Instructions
- Describe the architecture in under 200 words.
- Split the work into user stories, each independently shippable.
`,
	"tasks": `# Tasks

Break every story of the plan into small tasks.

## Input
{{.Plan}}

## Output
JSON: {"stories":[{"id":1,"title":"...","tasks":[{"id":1,"title":"..."}]}]}
`,
	"implement": `# Implement

Implement exactly one task. Return the full content of every file you change.

## Story
{{.Story}}

## Task
{{.Task}}

## Acceptance criteria
{{.Criteria}}
`,
}

func demoStepInput(ref StepRef, flowInput string) string {
	head := strings.SplitN(demoPrompts[ref.Name], "\n## Input", 2)[0]
	return fmt.Sprintf("<!-- rendered from prompts/%s/%s.md -->\n%s\n## Input\n\n%s", ref.Dir(), ref.Name, head, flowInput)
}

func demoStepOutput(ref StepRef, s runSpec, status Status) string {
	if status == StatusFailed {
		return fmt.Sprintf("# Plan: %s\n\n## Architecture\n\nThe worker is split into a consumer, a billing processor and an\nidempotency ledger so that redelivered messages are\n\n<!-- output truncated: %s -->\n", s.title, s.failure)
	}

	switch ref.Name {
	case "clarify":
		return fmt.Sprintf("# Clarifications: %s\n\n## Questions resolved\n\n1. **Target platform?** macOS and Linux; no Windows-specific code.\n2. **Config file?** None — flags only.\n3. **Error output?** Human readable on stderr, exit code 1.\n\n## Assumptions\n\n- Single user, local database.\n- No network access required.\n", s.title)
	case "plan":
		var b strings.Builder
		fmt.Fprintf(&b, "# Plan: %s\n\n## Architecture\n\nA thin CLI layer over a typed store. The store owns the SQLite\nconnection and migrations; commands only map flags to store calls.\n\n## Stories\n\n", s.title)
		for _, st := range s.stories {
			fmt.Fprintf(&b, "%d. **%s** — %s\n", st.Num, st.Title, st.Summary)
		}
		return b.String()
	case "tasks":
		var b strings.Builder
		b.WriteString("{\n  \"stories\": [\n")
		for i, st := range s.stories {
			fmt.Fprintf(&b, "    {\n      \"id\": %d,\n      \"title\": %q,\n      \"tasks\": [\n", st.Num, st.Title)
			for j, t := range st.Tasks {
				fmt.Fprintf(&b, "        {\"id\": %d, \"title\": %q}", t.Num, t.Title)
				if j < len(st.Tasks)-1 {
					b.WriteByte(',')
				}
				b.WriteByte('\n')
			}
			b.WriteString("      ]\n    }")
			if i < len(s.stories)-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		b.WriteString("  ]\n}\n")
		return b.String()
	}
	return ""
}

func demoTaskInput(t Task, story string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<!-- rendered from prompts/4.implement/implement.md -->\n# Implement\n\n## Story\n\n%s\n\n## Task\n\n%s — %s\n\n%s\n\n## Acceptance criteria\n\n", story, t.Code(), t.Title, t.Summary)
	for _, c := range t.Criteria {
		fmt.Fprintf(&b, "- %s\n", c)
	}
	return b.String()
}

func demoTaskOutput(t Task) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s — %s\n\n## Changes\n\n- internal/store/%s.go (new)\n- internal/store/store.go (modified)\n\n## Checklist\n\n", t.Code(), t.Title, strings.ToLower(strings.ReplaceAll(t.Title, " ", "_")))
	for _, c := range t.Criteria {
		fmt.Fprintf(&b, "- [x] %s\n", c)
	}
	b.WriteString("\n~~~go\n// generated code elided in demo\n~~~\n")
	return b.String()
}
