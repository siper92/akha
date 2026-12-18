package versionkey

import (
	"errors"
	"fmt"
)

var ErrInvalidKey = errors.New("version key: invalid key")

const (
	KeyStep    = "step"
	KeyKind    = "kind"
	KeyVersion = "v"
	KeyFlow    = "flow"
	KeyStory   = "story"
	KeyTask    = "task"
	KeySection = "sec"
	KeyModel   = "model"
	KeyPath    = "path"
	KeyBy      = "by"
	KeyFrom    = "from"
	KeyStatus  = "status"
	KeyTag     = "tag"
)

func validName(name string) error {
	if name == "" {
		return fmt.Errorf("empty key name: %w", ErrInvalidKey)
	}

	for i := 0; i < len(name); i++ {
		c := name[i]
		isLower := c >= 'a' && c <= 'z'
		isRest := (c >= '0' && c <= '9') || c == '_' || c == '.' || c == '-'
		if isLower || (i > 0 && isRest) {
			continue
		}

		return fmt.Errorf("bad key name %q: %w", name, ErrInvalidKey)
	}

	return nil
}
