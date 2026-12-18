package versionkey

import (
	"fmt"
	"strings"
)

func Parse(s string) (Key, error) {
	data, err := ParseData(s)
	if err != nil {
		return nil, err
	}

	return New(data)
}

func ParseData(s string) (map[string]string, error) {
	data := map[string]string{}
	if s == "" {
		return data, nil
	}

	order := []string{}
	values := map[string][]string{}
	i := 0
	for {
		name, next, err := parseName(s, i)
		if err != nil {
			return nil, err
		}

		value, next, err := parseValue(s, next)
		if err != nil {
			return nil, err
		}

		if _, seen := values[name]; !seen {
			order = append(order, name)
		}
		values[name] = append(values[name], value)

		i = next
		if i >= len(s) {
			break
		}

		if s[i] != ',' {
			return nil, fmt.Errorf("expected ',' at %d: %w", i, ErrInvalidKey)
		}
		i++
	}

	for _, name := range order {
		data[name] = Join(values[name]...)
	}

	return data, nil
}

func parseName(s string, from int) (string, int, error) {
	i := from
	for i < len(s) && s[i] != '[' && s[i] != ']' && s[i] != ',' && s[i] != '\\' {
		i++
	}

	if i >= len(s) || s[i] != '[' {
		return "", 0, fmt.Errorf("entry without bracket at %d: %w", from, ErrInvalidKey)
	}

	name := s[from:i]
	if err := validName(name); err != nil {
		return "", 0, err
	}

	return name, i + 1, nil
}

func parseValue(s string, from int) (string, int, error) {
	var b strings.Builder
	i := from
	for i < len(s) {
		switch c := s[i]; c {
		case '\\':
			if i+1 >= len(s) {
				return "", 0, fmt.Errorf("dangling escape at %d: %w", i, ErrInvalidKey)
			}
			b.WriteByte(s[i+1])
			i += 2
		case '[':
			return "", 0, fmt.Errorf("unescaped '[' at %d: %w", i, ErrInvalidKey)
		case ']':
			return b.String(), i + 1, nil
		default:
			b.WriteByte(c)
			i++
		}
	}

	return "", 0, fmt.Errorf("unbalanced brackets: %w", ErrInvalidKey)
}

func Split(value string) []string {
	parts := []string{}
	var b strings.Builder
	i := 0
	for i < len(value) {
		c := value[i]
		switch {
		case c == '\\' && i+1 < len(value):
			b.WriteByte(value[i+1])
			i += 2
		case c == '|':
			parts = append(parts, b.String())
			b.Reset()
			i++
		default:
			b.WriteByte(c)
			i++
		}
	}

	return append(parts, b.String())
}
