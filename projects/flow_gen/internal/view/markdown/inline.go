package markdown

import "strings"

const escapable = "\\`*_[]()#+-.!<>|{}"

func esc(c byte) string {
	switch c {
	case '&':
		return "&amp;"
	case '<':
		return "&lt;"
	case '>':
		return "&gt;"
	case '"':
		return "&#34;"
	case '\'':
		return "&#39;"
	}

	return string([]byte{c})
}

func escape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		b.WriteString(esc(s[i]))
	}

	return b.String()
}

func isWord(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func inline(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if out, n := inlineAt(s, i); n > 0 {
			b.WriteString(out)
			i += n

			continue
		}

		b.WriteString(esc(s[i]))
		i++
	}

	return b.String()
}

func inlineAt(s string, i int) (string, int) {
	switch s[i] {
	case '\\':
		if i+1 < len(s) && strings.IndexByte(escapable, s[i+1]) >= 0 {
			return esc(s[i+1]), 2
		}
	case '`':
		return codeSpan(s, i)
	case '*', '_':
		return emphasis(s, i)
	case '[':
		return link(s, i)
	}

	return "", 0
}

func codeSpan(s string, i int) (string, int) {
	n := 0
	for i+n < len(s) && s[i+n] == '`' {
		n++
	}

	ticks := strings.Repeat("`", n)
	end := strings.Index(s[i+n:], ticks)
	if end < 0 {
		return escape(ticks), n
	}

	code := strings.TrimSpace(s[i+n : i+n+end])

	return "<code>" + escape(code) + "</code>", n + end + n
}

func emphasis(s string, i int) (string, int) {
	c := s[i]
	double := string([]byte{c, c})
	if strings.HasPrefix(s[i:], double) {
		end := strings.Index(s[i+2:], double)
		if end > 0 {
			return "<strong>" + inline(s[i+2:i+2+end]) + "</strong>", end + 4
		}

		return "", 0
	}

	if i+1 >= len(s) || s[i+1] == ' ' {
		return "", 0
	}

	if c == '_' && i > 0 && isWord(s[i-1]) {
		return "", 0
	}

	end := strings.IndexByte(s[i+1:], c)
	if end <= 0 || s[i+end] == ' ' {
		return "", 0
	}

	return "<em>" + inline(s[i+1:i+1+end]) + "</em>", end + 2
}

func link(s string, i int) (string, int) {
	closeAt := strings.IndexByte(s[i:], ']')
	if closeAt < 0 || i+closeAt+1 >= len(s) || s[i+closeAt+1] != '(' {
		return "", 0
	}

	end := strings.IndexByte(s[i+closeAt+2:], ')')
	if end < 0 {
		return "", 0
	}

	target := strings.TrimSpace(s[i+closeAt+2 : i+closeAt+2+end])
	if !safeURL(target) {
		return "", 0
	}

	text := s[i+1 : i+closeAt]
	out := `<a href="` + escape(target) + `" rel="noopener noreferrer">` + inline(text) + "</a>"

	return out, closeAt + 2 + end + 1
}

func safeURL(u string) bool {
	if u == "" {
		return false
	}

	for i := 0; i < len(u); i++ {
		if u[i] <= ' ' || u[i] == 0x7f || u[i] == '\\' {
			return false
		}
	}

	lower := strings.ToLower(u)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return true
	}

	if strings.HasPrefix(u, "//") {
		return false
	}

	head := u
	if idx := strings.IndexAny(u, "/?#"); idx >= 0 {
		head = u[:idx]
	}

	return !strings.Contains(head, ":")
}
