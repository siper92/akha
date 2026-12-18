package runctx

import (
	"fmt"
	"slices"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

const treeRootName = "."

type Node struct {
	Name     string
	Path     string
	Dir      bool
	Children []Node
	Entry    *FileEntry
}

func skipName(name string) bool {
	return name == VersionsDir || name == MetaFileName || strings.HasPrefix(name, DBFile)
}

func ReadTree(root vfs.FSService, m Meta) (Node, error) {
	children, err := readChildren(root, "", m)
	if err != nil {
		return Node{}, err
	}

	return Node{Name: treeRootName, Path: "", Dir: true, Children: children}, nil
}

func readChildren(root vfs.FSService, dir string, m Meta) ([]Node, error) {
	readName := dir
	if readName == "" {
		readName = "."
	}

	entries, err := root.ReadDir(readName)
	if err != nil {
		return nil, fmt.Errorf("tree read %q: %w", readName, err)
	}

	nodes := []Node{}
	for _, e := range entries {
		if skipName(e.Name) {
			continue
		}

		p := e.Name
		if dir != "" {
			p = dir + "/" + e.Name
		}

		n := Node{Name: e.Name, Path: p, Dir: e.Dir}
		if e.Dir {
			n.Children, err = readChildren(root, p, m)
			if err != nil {
				return nil, err
			}
		} else if entry, ok := m.Entry(p); ok {
			n.Entry = &entry
		}

		nodes = append(nodes, n)
	}

	slices.SortStableFunc(nodes, func(a, b Node) int {
		if a.Dir != b.Dir {
			if a.Dir {
				return -1
			}

			return 1
		}

		return strings.Compare(a.Name, b.Name)
	})

	return nodes, nil
}
