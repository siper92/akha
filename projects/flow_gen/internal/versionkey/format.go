package versionkey

import (
	"slices"
	"strings"
)

func Format(data map[string]string) (string, error) {
	names := make([]string, 0, len(data))
	for name := range data {
		if err := validName(name); err != nil {
			return "", err
		}
		names = append(names, name)
	}
	slices.Sort(names)

	entries := []string{}
	for _, name := range names {
		for _, v := range Split(data[name]) {
			entries = append(entries, name+"["+escapeString(v)+"]")
		}
	}

	return strings.Join(entries, ","), nil
}

func Join(values ...string) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = escapeMap(v)
	}

	return strings.Join(parts, "|")
}

func escapeString(v string) string {
	var b strings.Builder
	for i := 0; i < len(v); i++ {
		switch c := v[i]; c {
		case '\\', '[', ']', ',':
			b.WriteByte('\\')
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}

	return b.String()
}

func escapeMap(v string) string {
	var b strings.Builder
	for i := 0; i < len(v); i++ {
		switch c := v[i]; c {
		case '\\', '|':
			b.WriteByte('\\')
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}

	return b.String()
}
