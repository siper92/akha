package internal

// Page data types — one per page, the DATA passed to the templates.

// Page is the common frame every page carries (title, breadcrumbs).
type Page struct {
	Title    string
	AppTitle string
	EnvDir   string
	Crumbs   []Crumb
}

// Crumb is a breadcrumb; the last one has no Href.
type Crumb struct {
	Label string
	Href  string
}

// HomePage — GET /
type HomePage struct {
	Page
	Runs  []RunSummary
	Stats HomeStats
}

// FlowPage — GET /flow/:run
type FlowPage struct {
	Page
	Run       RunDetail
	Rail      []RailItem
	Implement *StepSummary // the step owning stories/tasks, nil if none
}

// StepFrame is shared by every step page: header, pipeline rail and tabs.
type StepFrame struct {
	Page
	Run  RunSummary
	Step StepSummary
	Rail []RailItem
	Tab  StepTab
	Tabs []TabLink
}

// StepPage — GET /flow/:run/step/:step
type StepPage struct {
	StepFrame
	Detail StepDetail
}

// StoriesPage — GET /flow/:run/step/:step/stories
type StoriesPage struct {
	StepFrame
	Stories []Story
}

// TasksPage — GET /flow/:run/step/:step/tasks
type TasksPage struct {
	StepFrame
	Tasks  []Task
	Counts []StatusCount
}

// MetricsPage — GET /flow/:run/step/:step/metrics
type MetricsPage struct {
	StepFrame
	Usage     Usage
	TokenBars []MetricBar
	TaskBars  []MetricBar
	Events    []MetricEvent
}

// FilePage — GET /flow/:run/file/*path
type FilePage struct {
	Page
	Run  RunSummary
	File FileDoc
}

// ErrorPage — 404 / 500
type ErrorPage struct {
	Page
	Code    int
	Message string
}

// HomeStats summarises all runs in the env folder.
type HomeStats struct {
	Total, Running, Done, Failed int
	Usage                        Usage
}

func (h HomeStats) Stats() []Stat {
	return []Stat{
		{Label: "Runs", Value: fmtInt(h.Total)},
		{Label: "Running", Value: fmtInt(h.Running)},
		{Label: "Done", Value: fmtInt(h.Done)},
		{Label: "Failed", Value: fmtInt(h.Failed)},
		{Label: "Tokens", Value: fmtCompact(h.Usage.TotalTokens())},
		{Label: "Spend", Value: fmtUSD(h.Usage.CostUSD)},
	}
}

func summarize(runs []RunSummary) HomeStats {
	h := HomeStats{Total: len(runs)}
	for _, r := range runs {
		switch r.Status {
		case StatusRunning:
			h.Running++
		case StatusDone:
			h.Done++
		case StatusFailed:
			h.Failed++
		}
		h.Usage = h.Usage.Add(r.Usage)
	}
	return h
}

// Stat is a single labelled number on a stat card.
type Stat struct {
	Label string
	Value string
	Hint  string
}

// RailItem is a step in the pipeline rail.
type RailItem struct {
	StepSummary
	Active bool
}

func rail(steps []StepSummary, active string) []RailItem {
	out := make([]RailItem, len(steps))
	for i, s := range steps {
		out[i] = RailItem{StepSummary: s, Active: s.Name == active}
	}
	return out
}

// StepTab is a sub page of a step.
type StepTab string

const (
	TabOverview StepTab = "overview"
	TabStories  StepTab = "stories"
	TabTasks    StepTab = "tasks"
	TabMetrics  StepTab = "metrics"
)

func (t StepTab) Label() string { return capitalize(string(t)) }

// TabLink is a tab in the step navigation.
type TabLink struct {
	Label  string
	Href   string
	Active bool
	Count  int
}

// MetricBar is a horizontal bar in a metrics chart.
type MetricBar struct {
	Label string
	Sub   string
	Value string
	Pct   int
	Tone  string // tailwind bg class
	Href  string
}
