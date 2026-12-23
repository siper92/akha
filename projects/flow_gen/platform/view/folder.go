package view

import (
	"fmt"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
)

func FolderMarkdown(tree runctx.Node, meta runctx.Meta) string {
	title := meta.Context
	if title == "" {
		title = tree.Name
	}

	var b strings.Builder
	b.WriteString("# " + title + "\n\n")
	writeDir(&b, tree, 0)

	return b.String()
}

func writeDir(b *strings.Builder, dir runctx.Node, depth int) {
	files := 0
	for _, n := range dir.Children {
		if n.Dir {
			continue
		}

		b.WriteString(fileLine(n))
		files++
	}

	if files > 0 {
		b.WriteString("\n")
	}

	for _, n := range dir.Children {
		if !n.Dir {
			continue
		}

		level := min(depth+2, 3)
		name := n.Name
		if depth+1 >= 3 {
			name = n.Path
		}

		b.WriteString(strings.Repeat("#", level) + " " + name + "\n\n")
		writeDir(b, n, depth+1)
	}
}

func fileLine(n runctx.Node) string {
	line := "- `" + n.Name + "`"
	if n.Entry != nil {
		line += fmt.Sprintf(" v%d", n.Entry.Head)
		if n.Entry.Kind != "" {
			line += " (" + n.Entry.Kind + ")"
		}
	}

	return line + "\n"
}
