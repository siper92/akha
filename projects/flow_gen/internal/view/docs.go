package view

import (
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/versionkey"
	"github.com/siper92/akha/projects/flow_gen/internal/view/markdown"
	"github.com/siper92/akha/projects/flow_gen/internal/view/nav"
	"github.com/siper92/akha/projects/flow_gen/internal/view/section"
)

var docKinds = []string{"def", "input", "output"}

type docRef struct {
	Path  string
	Step  string
	Kind  string
	Entry *runctx.FileEntry
}

func (ref docRef) heading() string {
	if ref.Step != "" {
		return strings.TrimSpace(ref.Step + " " + ref.Kind)
	}

	return ref.Path
}

func entryRef(e runctx.FileEntry) (docRef, bool) {
	if !safePath(e.Path) {
		return docRef{}, false
	}

	return docRef{Path: e.Path, Step: e.Step, Kind: e.Kind, Entry: &e}, true
}

func (st *state) resolveDoc(key versionkey.Key) (docRef, bool) {
	if p := keyGet(key, versionkey.KeyPath); p != "" {
		return st.docByPath(p)
	}

	step := keyGet(key, versionkey.KeyStep)
	if step == "" {
		return docRef{}, false
	}

	if kind := keyGet(key, versionkey.KeyKind); kind != "" {
		return st.docByStepKind(step, kind)
	}

	for _, kind := range []string{"output", "input", "def"} {
		if ref, ok := st.docByStepKind(step, kind); ok {
			return ref, true
		}
	}

	return docRef{}, false
}

func (st *state) docByPath(p string) (docRef, bool) {
	if !safePath(p) {
		return docRef{}, false
	}

	if e, ok := st.meta.Entry(p); ok {
		return entryRef(e)
	}

	if _, ok := st.files[p]; ok {
		return docRef{Path: p}, true
	}

	return docRef{}, false
}

func (st *state) docByStepKind(step string, kind string) (docRef, bool) {
	if e, ok := st.meta.Find(step, kind); ok {
		if ref, ok := entryRef(e); ok {
			return ref, true
		}
	}

	p, ok := st.guessPath(step, kind)
	if !ok {
		return docRef{}, false
	}

	if e, ok := st.meta.Entry(p); ok {
		return entryRef(e)
	}

	return docRef{Path: p, Step: step, Kind: kind}, true
}

func (st *state) guessPath(step string, kind string) (string, bool) {
	for _, p := range st.fileList {
		name := path.Base(p)

		switch kind {
		case "def":
			if strings.HasPrefix(p, runctx.PromptsDir+"/") && name == step+".md" {
				return p, true
			}
		case "input":
			if strings.HasPrefix(p, runctx.ExecDir+"/") && name == step+"_input.md" {
				return p, true
			}
		case "output":
			if strings.HasPrefix(p, runctx.ExecDir+"/") && strings.HasPrefix(name, step+"_output.") {
				return p, true
			}
		}
	}

	return "", false
}

func (st *state) readDoc(ref docRef, version int) (string, int, error) {
	if ref.Entry == nil || len(ref.Entry.Versions) == 0 {
		content, err := st.root.ReadFile(ref.Path)

		return content, 0, err
	}

	head := ref.Entry.Head
	target := version
	if target == 0 {
		target = head
	}

	if target == head {
		if content, err := st.root.ReadFile(ref.Path); err == nil {
			return content, head, nil
		}
	}

	for _, v := range ref.Entry.Versions {
		if v.Version != target {
			continue
		}

		if !safePath(v.Snapshot) {
			return "", 0, errors.New("invalid snapshot path")
		}

		content, err := st.root.ReadFile(v.Snapshot)

		return content, target, err
	}

	return "", 0, fmt.Errorf("version %d not found", target)
}

func outlineOf(md string) []outlineItem {
	var items []outlineItem
	for _, s := range section.Flatten(section.Parse(md)) {
		items = append(items, outlineItem{Level: min(s.Level, 4), Title: s.Title, Anchor: "#" + s.Slug})
	}

	return items
}

func (st *state) treeDoc() (docView, []outlineItem) {
	md := FolderMarkdown(st.tree, st.meta)

	return docView{Title: "Folder structure", Path: st.contextName(), HTML: markdown.Render(md)}, outlineOf(md)
}

func (st *state) stepDoc(p nav.Params, step string) (docView, []outlineItem, docRef) {
	ref, ok := st.resolveDoc(p.Key)
	if !ok {
		title := step
		if title == "" {
			title = "Document"
		}

		return docView{Title: title, Message: "No document found for this selection.", Tabs: st.tabs(p, docRef{}, step)}, nil, docRef{}
	}

	if step == "" {
		step = ref.Step
	}

	doc := docView{
		Title:   ref.heading(),
		Path:    ref.Path,
		Tabs:    st.tabs(p, ref, step),
		EditURL: st.editURL(p, ref),
	}

	content, shown, err := st.readDoc(ref, atoi(keyGet(p.Key, versionkey.KeyVersion)))
	if err != nil {
		doc.Message = "Cannot read document: " + err.Error()

		return doc, nil, ref
	}

	doc.Version = shown
	doc.VersionOptions = st.versionOptions(p, ref, shown)

	md := content
	if strings.HasSuffix(ref.Path, ".json") {
		md = "~~~~~~json\n" + content + "\n~~~~~~"
	}

	doc.HTML = markdown.Render(md)

	return doc, outlineOf(md), ref
}

func (st *state) editURL(p nav.Params, ref docRef) string {
	key := nav.Params{Run: p.Run}.With(versionkey.KeyPath, ref.Path)
	if v := keyGet(p.Key, versionkey.KeyVersion); v != "" {
		key = key.With(versionkey.KeyVersion, v)
	}

	return key.URL("/edit")
}

func (st *state) tabs(p nav.Params, ref docRef, step string) []linkItem {
	if step == "" {
		return nil
	}

	var tabs []linkItem
	for _, kind := range docKinds {
		if _, ok := st.docByStepKind(step, kind); !ok {
			continue
		}

		url := p.Keep().With(versionkey.KeyStep, step).With(versionkey.KeyKind, kind).URL("/")
		tabs = append(tabs, linkItem{Label: kind, URL: url, Active: ref.Kind == kind})
	}

	return tabs
}

func (st *state) versionOptions(p nav.Params, ref docRef, shown int) []versionOption {
	if ref.Entry == nil || len(ref.Entry.Versions) < 2 {
		return nil
	}

	keep := p.Keep(versionkey.KeyStep, versionkey.KeyKind, versionkey.KeyPath)
	if keyGet(keep.Key, versionkey.KeyPath) == "" && (keyGet(keep.Key, versionkey.KeyStep) == "" || keyGet(keep.Key, versionkey.KeyKind) == "") {
		keep = nav.Params{Run: p.Run}.With(versionkey.KeyPath, ref.Path)
	}

	var opts []versionOption
	for i := len(ref.Entry.Versions) - 1; i >= 0; i-- {
		v := ref.Entry.Versions[i]
		label := fmt.Sprintf("v%d", v.Version)
		if v.Version == ref.Entry.Head {
			label += " (head)"
		}

		label += " - " + v.Created.Format("2006-01-02 15:04")
		if by := keyGet(parseKey(v.Meta), versionkey.KeyBy); by != "" {
			label += " - " + by
		}

		opts = append(opts, versionOption{
			Label:    label,
			Value:    keyString(keep.With(versionkey.KeyVersion, strconv.Itoa(v.Version)).Key),
			Selected: v.Version == shown,
		})
	}

	return opts
}

func parseKey(s string) versionkey.Key {
	k, err := versionkey.Parse(s)
	if err != nil {
		return nil
	}

	return k
}
