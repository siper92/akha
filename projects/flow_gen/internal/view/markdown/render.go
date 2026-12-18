package markdown

import (
	"html/template"
	"strconv"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/view/section"
)

type renderer struct {
	slugs *section.Slugger
	ids   bool
}

func Render(md string) template.HTML {
	r := &renderer{slugs: section.NewSlugger(), ids: true}
	text := strings.ReplaceAll(strings.ReplaceAll(md, "\r\n", "\n"), "\r", "\n")

	return template.HTML(r.blocks(strings.Split(text, "\n")))
}

func (r *renderer) nested() *renderer {
	return &renderer{slugs: section.NewSlugger()}
}

func (r *renderer) blocks(lines []string) string {
	var out strings.Builder
	i := 0
	for i < len(lines) {
		line := lines[i]

		if strings.TrimSpace(line) == "" {
			i++

			continue
		}

		if marker, info := fenceOpen(line); marker != "" {
			chunk, next := fenceBlock(lines, i, marker, info)
			out.WriteString(chunk)
			i = next

			continue
		}

		if isRule(line) {
			out.WriteString("<hr>\n")
			i++

			continue
		}

		if level, title, ok := section.ParseHeading(line); ok {
			out.WriteString(r.heading(level, title))
			i++

			continue
		}

		if isQuote(line) {
			chunk, next := r.quote(lines, i)
			out.WriteString(chunk)
			i = next

			continue
		}

		if isTableStart(lines, i) {
			chunk, next := table(lines, i)
			out.WriteString(chunk)
			i = next

			continue
		}

		if _, _, _, ok := listMarker(line); ok {
			chunk, next := r.list(lines, i)
			out.WriteString(chunk)
			i = next

			continue
		}

		chunk, next := paragraph(lines, i)
		out.WriteString(chunk)
		i = next
	}

	return out.String()
}

func (r *renderer) heading(level int, title string) string {
	id := ""
	if r.ids {
		id = ` id="` + r.slugs.Next(title) + `"`
	}

	tag := "h" + strconv.Itoa(level)

	return "<" + tag + id + ">" + inline(title) + "</" + tag + ">\n"
}

func fenceOpen(line string) (string, string) {
	s := strings.TrimLeft(line, " ")
	if len(line)-len(s) > 3 || len(s) < 3 {
		return "", ""
	}

	c := s[0]
	if c != '`' && c != '~' {
		return "", ""
	}

	n := 0
	for n < len(s) && s[n] == c {
		n++
	}

	if n < 3 {
		return "", ""
	}

	info := strings.TrimSpace(s[n:])
	if c == '`' && strings.Contains(info, "`") {
		return "", ""
	}

	return strings.Repeat(string([]byte{c}), n), info
}

func langClass(info string) string {
	fields := strings.Fields(info)
	if len(fields) == 0 {
		return ""
	}

	var b strings.Builder
	for _, c := range strings.ToLower(fields[0]) {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '+' || c == '-' {
			b.WriteRune(c)
		}
	}

	if b.Len() == 0 {
		return ""
	}

	return ` class="language-` + b.String() + `"`
}

func fenceBlock(lines []string, i int, marker string, info string) (string, int) {
	var code []string
	j := i + 1
	for j < len(lines) {
		t := strings.TrimSpace(lines[j])
		if strings.HasPrefix(t, marker) && strings.Trim(t, marker[:1]) == "" {
			j++

			break
		}

		code = append(code, lines[j])
		j++
	}

	body := escape(strings.Join(code, "\n"))

	return "<pre><code" + langClass(info) + ">" + body + "\n</code></pre>\n", j
}

func isRule(line string) bool {
	t := strings.ReplaceAll(strings.TrimSpace(line), " ", "")
	if len(t) < 3 {
		return false
	}

	c := t[0]
	if c != '-' && c != '*' && c != '_' {
		return false
	}

	return strings.Trim(t, string([]byte{c})) == ""
}

func isQuote(line string) bool {
	s := strings.TrimLeft(line, " ")

	return len(line)-len(s) <= 3 && strings.HasPrefix(s, ">")
}

func (r *renderer) quote(lines []string, i int) (string, int) {
	var inner []string
	j := i
	for j < len(lines) && isQuote(lines[j]) {
		t := strings.TrimPrefix(strings.TrimLeft(lines[j], " "), ">")
		inner = append(inner, strings.TrimPrefix(t, " "))
		j++
	}

	return "<blockquote>\n" + r.nested().blocks(inner) + "</blockquote>\n", j
}

func splitRow(line string) []string {
	t := strings.TrimSpace(line)
	t = strings.TrimPrefix(t, "|")
	t = strings.TrimSuffix(t, "|")
	t = strings.ReplaceAll(t, `\|`, "\x00")

	parts := strings.Split(t, "|")
	cells := make([]string, len(parts))
	for i, p := range parts {
		cells[i] = strings.TrimSpace(strings.ReplaceAll(p, "\x00", "|"))
	}

	return cells
}

func isSepCell(c string) bool {
	c = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(c), ":"), ":")

	return c != "" && strings.Trim(c, "-") == ""
}

func isTableStart(lines []string, i int) bool {
	if i+1 >= len(lines) || !strings.Contains(lines[i], "|") || !strings.Contains(lines[i+1], "-") {
		return false
	}

	for _, c := range splitRow(lines[i+1]) {
		if !isSepCell(c) {
			return false
		}
	}

	return true
}

func table(lines []string, i int) (string, int) {
	var b strings.Builder
	b.WriteString("<table>\n<thead><tr>")
	for _, c := range splitRow(lines[i]) {
		b.WriteString("<th>" + inline(c) + "</th>")
	}

	b.WriteString("</tr></thead>\n<tbody>\n")

	j := i + 2
	for j < len(lines) && strings.TrimSpace(lines[j]) != "" && strings.Contains(lines[j], "|") {
		b.WriteString("<tr>")
		for _, c := range splitRow(lines[j]) {
			b.WriteString("<td>" + inline(c) + "</td>")
		}

		b.WriteString("</tr>\n")
		j++
	}

	b.WriteString("</tbody>\n</table>\n")

	return b.String(), j
}

func indentOf(line string) int {
	return len(line) - len(strings.TrimLeft(line, " "))
}

func listMarker(line string) (int, bool, string, bool) {
	s := strings.TrimLeft(line, " ")
	indent := len(line) - len(s)

	if len(s) >= 2 && (s[0] == '-' || s[0] == '*' || s[0] == '+') && s[1] == ' ' {
		return indent, false, s[2:], true
	}

	j := 0
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}

	if j > 0 && j <= 9 && j+1 < len(s) && (s[j] == '.' || s[j] == ')') && s[j+1] == ' ' {
		return indent, true, s[j+2:], true
	}

	return 0, false, "", false
}

type listItem struct {
	text string
	sub  []string
}

func dedent(lines []string) []string {
	minIndent := -1
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}

		if n := indentOf(l); minIndent < 0 || n < minIndent {
			minIndent = n
		}
	}

	out := make([]string, len(lines))
	for i, l := range lines {
		if minIndent > 0 && len(l) >= minIndent {
			l = l[minIndent:]
		}
		out[i] = l
	}

	return out
}

func (r *renderer) list(lines []string, i int) (string, int) {
	base, ordered, _, _ := listMarker(lines[i])

	var items []*listItem
	j := i

loop:
	for j < len(lines) {
		line := lines[j]

		if strings.TrimSpace(line) == "" {
			k := j + 1
			for k < len(lines) && strings.TrimSpace(lines[k]) == "" {
				k++
			}

			if k >= len(lines) || len(items) == 0 {
				break loop
			}

			ind := indentOf(lines[k])
			_, ord, _, isItem := listMarker(lines[k])
			if ind > base || (isItem && ind == base && ord == ordered) {
				if ind > base {
					cur := items[len(items)-1]
					cur.sub = append(cur.sub, "")
				}

				j = k

				continue
			}

			break loop
		}

		ind := indentOf(line)
		_, ord, text, isItem := listMarker(line)

		switch {
		case isItem && ind == base && ord == ordered:
			items = append(items, &listItem{text: text})
		case len(items) > 0 && ind > base:
			cur := items[len(items)-1]
			cur.sub = append(cur.sub, line)
		default:
			break loop
		}

		j++
	}

	tag := "ul"
	if ordered {
		tag = "ol"
	}

	var b strings.Builder
	b.WriteString("<" + tag + ">\n")
	for _, it := range items {
		b.WriteString("<li>" + inline(strings.TrimSpace(it.text)))
		if len(it.sub) > 0 {
			b.WriteString("\n" + r.nested().blocks(dedent(it.sub)))
		}

		b.WriteString("</li>\n")
	}

	b.WriteString("</" + tag + ">\n")

	return b.String(), j
}

func startsBlock(lines []string, j int) bool {
	line := lines[j]
	if marker, _ := fenceOpen(line); marker != "" {
		return true
	}

	if isRule(line) || isQuote(line) {
		return true
	}

	if _, _, ok := section.ParseHeading(line); ok {
		return true
	}

	if _, _, _, ok := listMarker(line); ok {
		return true
	}

	return isTableStart(lines, j)
}

func paragraph(lines []string, i int) (string, int) {
	parts := []string{strings.TrimSpace(lines[i])}
	j := i + 1
	for j < len(lines) && strings.TrimSpace(lines[j]) != "" && !startsBlock(lines, j) {
		parts = append(parts, strings.TrimSpace(lines[j]))
		j++
	}

	return "<p>" + inline(strings.Join(parts, "\n")) + "</p>\n", j
}
