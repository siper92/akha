package vfs

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
)

const rootDir = "."

var (
	ErrNotFound    = errors.New("file service: file not found")
	ErrInvalidPath = errors.New("file service: invalid path")
	ErrRootDir     = errors.New("file service: operation not allowed on the root dir")
	ErrIsDir       = errors.New("file service: path is a directory")
	ErrNotDir      = errors.New("file service: path is not a directory")
)

type Entry struct {
	Name string
	Dir  bool
}

type FSService interface {
	WriteFile(name string, content string) error
	ReadFile(name string) (string, error)
	Exists(name string) (bool, error)
	DeleteFile(name string) error
	ReadDir(name string) ([]Entry, error)
	CreateDir(name string) error
	DeleteDir(name string) error
}

func cleanPath(name string) (string, error) {
	cleaned := path.Clean(filepath.ToSlash(name))
	if !fs.ValidPath(cleaned) {
		return "", fmt.Errorf("%w: %s", ErrInvalidPath, name)
	}

	return cleaned, nil
}

func cleanNonRoot(name string) (string, error) {
	cleaned, err := cleanPath(name)
	if err != nil {
		return "", err
	}

	if cleaned == rootDir {
		return "", fmt.Errorf("%w: %q", ErrRootDir, name)
	}

	return cleaned, nil
}
