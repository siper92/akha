package runctx

import (
	"path"
	"strconv"
	"strings"
)

const (
	MetaFileName  = ".versioned.yaml"
	DBFile        = "gen.db"
	PromptsDir    = "prompts"
	ExecDir       = "exec"
	OutputDir     = "output"
	VersionsDir   = ".versions"
	FlowInputFile = "exec/flow_input"
	MetricsFile   = "metrics.jsonl"
	LayoutVersion = 1
)

type Layout struct{ Flow string }

func NewLayout(flow string) Layout {
	return Layout{Flow: flow}
}

func (l Layout) StepDefPath(order int, step string) string {
	return PromptsDir + "/" + strconv.Itoa(order) + "." + step + "/" + step + ".md"
}

func (l Layout) FlowInput() string {
	return FlowInputFile
}

func (l Layout) FlowDir() string {
	return ExecDir + "/" + l.Flow
}

func (l Layout) StepInput(step string) string {
	return l.FlowDir() + "/" + step + "_input.md"
}

func (l Layout) StepOutput(step string, ext string) string {
	return l.FlowDir() + "/" + step + "_output" + ext
}

func (l Layout) TaskFile(story int64, task int64, role string) string {
	name := "story_" + strconv.FormatInt(story, 10) + "_task_" + strconv.FormatInt(task, 10) + "_" + role + ".md"

	return l.FlowDir() + "/implement/" + name
}

func (l Layout) CallFile(step string, taskID int64, seq int, role string) string {
	name := "t" + strconv.FormatInt(taskID, 10) + "_" + strconv.Itoa(seq) + "_" + role + ".md"

	return l.FlowDir() + "/calls/" + step + "/" + name
}

func SnapshotPath(name string, version int) string {
	return VersionsDir + "/" + name + "/v" + strconv.Itoa(version) + path.Ext(name)
}

func ParseStepDir(dir string) (order int, step string, ok bool) {
	num, id, found := strings.Cut(dir, ".")
	if !found || id == "" {
		return 0, "", false
	}

	n, err := strconv.Atoi(num)
	if err != nil {
		return 0, "", false
	}

	return n, id, true
}
