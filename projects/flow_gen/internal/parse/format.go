package parse

import "strings"

const (
	FORMAT_SECTION_KEY  = "@format"
	DEFAULT_FORMAT_KIND = "text"

	minFence = 3
)

type Format struct {
	Kind string
	Body string
}

func ParseFormat(step *MDFlowStep) (Format, bool) {
	if step == nil {
		return Format{}, false
	}
	answers, ok := step.Section(ANSWERS_SECTION_KEY)
	if !ok {
		return Format{}, false
	}

	sec, ok := answers.Content().Subsections().Section(FORMAT_SECTION_KEY)
	if !ok {
		return Format{}, false
	}

	text := strings.TrimSpace(sec.Content().String())
	if text == "" {
		return Format{}, false
	}

	if format, ok := fencedFormat(text); ok {
		return format, true
	}

	if len(strings.Fields(text)) == 1 {
		return Format{Kind: text}, true
	}
	return Format{Kind: DEFAULT_FORMAT_KIND, Body: text}, true
}

func ExtractFormat(def *MDFlowStep) (string, bool) {
	format, ok := ParseFormat(def)
	if !ok || format.Kind != "json" {
		return "", false
	}

	return strings.TrimSpace(format.Body), true
}

func fencedFormat(text string) (Format, bool) {
	var (
		f    fence
		kind string
		body []string
	)

	for _, line := range strings.Split(text, "\n") {
		wasOpen := f.open()
		f.next(line)

		switch {
		case !wasOpen && f.open():
			kind = fenceKind(line)
		case wasOpen && !f.open():
			return Format{Kind: kind, Body: strings.Join(trimBlank(body), "\n")}, true
		case wasOpen:
			body = append(body, line)
		}
	}

	if f.open() {
		return Format{Kind: kind, Body: strings.Join(trimBlank(body), "\n")}, true
	}

	return Format{}, false
}

func fenceKind(line string) string {
	info := strings.Fields(strings.TrimLeft(strings.TrimSpace(line), "`"))
	if len(info) == 0 {
		return DEFAULT_FORMAT_KIND
	}

	return info[0]
}

type fence struct {
	size int
}

func (f *fence) open() bool { return f.size > 0 }

func (f *fence) next(line string) {
	line = strings.TrimSpace(line)
	rest := strings.TrimLeft(line, "`")
	size := len(line) - len(rest)
	if size < minFence {
		return
	}

	switch {
	case !f.open():
		if !strings.Contains(rest, "`") {
			f.size = size
		}
	case size >= f.size && rest == "":
		f.size = 0
	}
}
