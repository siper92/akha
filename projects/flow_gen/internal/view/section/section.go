package section

import (
	"strconv"
	"strings"
	"unicode"
)

type Section struct {
	Level    int
	Title    string
	Slug     string
	Line     int
	Body     string
	Children []*Section
}

type Slugger struct {
	seen map[string]int
}

func NewSlugger() *Slugger {
	return &Slugger{seen: map[string]int{}}
}

func (s *Slugger) Next(title string) string {
	base := Slug(title)
	n := s.seen[base]
	s.seen[base] = n + 1

	if n == 0 {
		return base
	}

	return base + "-" + strconv.Itoa(n)
}

func Slug(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			dash = false

			continue
		}

		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}

	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "section"
	}

	return out
}

func ParseHeading(line string) (int, string, bool) {
	s := strings.TrimLeft(line, " ")
	if len(line)-len(s) > 3 {
		return 0, "", false
	}

	n := 0
	for n < len(s) && s[n] == '#' {
		n++
	}

	if n == 0 || n > 6 {
		return 0, "", false
	}

	rest := s[n:]
	if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		return 0, "", false
	}

	title := strings.TrimSpace(rest)
	trimmed := strings.TrimRight(title, "#")
	if trimmed != title && (trimmed == "" || strings.HasSuffix(trimmed, " ")) {
		title = strings.TrimSpace(trimmed)
	}

	return n, title, true
}

func fenceChar(line string) byte {
	s := strings.TrimLeft(line, " ")
	if len(line)-len(s) > 3 || len(s) < 3 {
		return 0
	}

	if strings.HasPrefix(s, "```") {
		return '`'
	}

	if strings.HasPrefix(s, "~~~") {
		return '~'
	}

	return 0
}

func Parse(md string) []*Section {
	text := strings.ReplaceAll(strings.ReplaceAll(md, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(text, "\n")
	slugs := NewSlugger()

	var roots []*Section
	var stack []*Section
	var cur *Section
	var body []string

	flush := func() {
		if cur != nil {
			cur.Body = strings.Trim(strings.Join(body, "\n"), "\n")
		}
		body = nil
	}

	var fence byte
	for i, line := range lines {
		if c := fenceChar(line); c != 0 {
			if fence == 0 {
				fence = c
			} else if fence == c {
				fence = 0
			}
			body = append(body, line)

			continue
		}

		if fence == 0 {
			if level, title, ok := ParseHeading(line); ok {
				flush()

				s := &Section{Level: level, Title: title, Slug: slugs.Next(title), Line: i + 1}
				for len(stack) > 0 && stack[len(stack)-1].Level >= level {
					stack = stack[:len(stack)-1]
				}

				if len(stack) == 0 {
					roots = append(roots, s)
				} else {
					parent := stack[len(stack)-1]
					parent.Children = append(parent.Children, s)
				}

				stack = append(stack, s)
				cur = s

				continue
			}
		}

		body = append(body, line)
	}

	flush()

	return roots
}

func Flatten(secs []*Section) []*Section {
	var out []*Section
	for _, s := range secs {
		out = append(out, s)
		out = append(out, Flatten(s.Children)...)
	}

	return out
}

func Find(secs []*Section, slug string) (*Section, bool) {
	for _, s := range Flatten(secs) {
		if s.Slug == slug {
			return s, true
		}
	}

	return nil, false
}
