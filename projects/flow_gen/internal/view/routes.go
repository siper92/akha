package view

import (
	"bytes"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/version"
	"github.com/siper92/akha/projects/flow_gen/internal/versionkey"
	"github.com/siper92/akha/projects/flow_gen/internal/view/nav"
)

const maxFormBytes = 4 << 20

var (
	errNotFound     = errors.New("document not found")
	errForbidden    = errors.New("cross-origin request rejected")
	errEmptyContent = errors.New("content must not be empty")
)

func (s *server) render(w http.ResponseWriter, code int, name string, data any) {
	var buf bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	_, _ = w.Write(buf.Bytes())
}

func (s *server) fail(w http.ResponseWriter, code int, err error) {
	s.render(w, code, "error", errorPage{
		base:    base{Title: "error", Context: s.params.Root},
		Code:    code,
		Message: err.Error(),
	})
}

func (s *server) static(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(s.css)
}

func (s *server) open(w http.ResponseWriter, r *http.Request, writable bool) (*state, bool) {
	st, err := s.load(r, writable)
	if err != nil {
		s.fail(w, statusFor(err), err)

		return nil, false
	}

	if err := st.loadNav(); err != nil {
		st.close()
		s.fail(w, http.StatusInternalServerError, err)

		return nil, false
	}

	return st, true
}

func (s *server) home(w http.ResponseWriter, r *http.Request) {
	st, ok := s.open(w, r, false)
	if !ok {
		return
	}

	defer st.close()

	p := st.params
	treeView := keyGet(p.Key, keyDoc) == "tree"
	step := keyGet(p.Key, versionkey.KeyStep)
	if step == "" && !treeView && keyGet(p.Key, versionkey.KeyPath) == "" && len(st.stepList) > 0 {
		step = st.stepList[0].ID
		p = p.With(versionkey.KeyStep, step)
	}

	var page homePage
	if treeView {
		page.Doc, page.Outline = st.treeDoc()
		page.OutlineTitle = "Folder outline"
		step = ""
	} else {
		var ref docRef
		page.Doc, page.Outline, ref = st.stepDoc(p, step)
		page.OutlineTitle = "Document outline"
		if step == "" {
			step = ref.Step
		}
	}

	if step == stepImplement {
		cards, err := st.cards(p)
		if err != nil {
			s.fail(w, http.StatusInternalServerError, err)

			return
		}

		page.Cards = cards
	}

	page.base = st.base("viewer", step)
	page.Steps = st.stepRows(step)

	s.render(w, http.StatusOK, "home", page)
}

func (s *server) search(w http.ResponseWriter, r *http.Request) {
	st, ok := s.open(w, r, false)
	if !ok {
		return
	}

	defer st.close()

	page := searchPage{base: st.base("search", "")}

	if q := strings.TrimSpace(st.params.Query); q != "" {
		results, err := st.search(q)
		if err != nil {
			s.fail(w, http.StatusInternalServerError, err)

			return
		}

		page.Searched = true
		page.Results = results
	}

	s.render(w, http.StatusOK, "search", page)
}

func (s *server) editGet(w http.ResponseWriter, r *http.Request) {
	st, ok := s.open(w, r, false)
	if !ok {
		return
	}

	defer st.close()

	ref, found := st.resolveDoc(st.params.Key)
	if !found {
		s.fail(w, http.StatusNotFound, errNotFound)

		return
	}

	content, shown, err := st.readDoc(ref, atoi(keyGet(st.params.Key, versionkey.KeyVersion)))
	if err != nil {
		s.fail(w, http.StatusInternalServerError, err)

		return
	}

	s.render(w, http.StatusOK, "edit", editPage{
		base:      st.base("edit", ref.Step),
		Heading:   ref.heading(),
		Path:      ref.Path,
		KeyValue:  keyString(st.params.Key),
		Content:   content,
		CancelURL: st.params.Keep(versionkey.KeyStep, versionkey.KeyKind, versionkey.KeyPath, versionkey.KeyVersion).URL("/"),
		Version:   shown,
	})
}

func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}

	u, err := url.Parse(origin)

	return err == nil && u.Host == r.Host
}

func (s *server) editPost(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		s.fail(w, http.StatusForbidden, errForbidden)

		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)

	st, ok := s.open(w, r, true)
	if !ok {
		return
	}

	defer st.close()

	ref, found := st.resolveDoc(st.params.Key)
	if !found {
		s.fail(w, http.StatusNotFound, errNotFound)

		return
	}

	content := strings.ReplaceAll(r.PostFormValue("content"), "\r\n", "\n")
	if strings.TrimSpace(content) == "" {
		s.fail(w, http.StatusBadRequest, errEmptyContent)

		return
	}

	saved, err := st.saveDoc(ref, content, strings.TrimSpace(r.PostFormValue("note")))
	if err != nil {
		s.fail(w, http.StatusInternalServerError, err)

		return
	}

	target := nav.Params{Run: st.params.Run}.
		With(versionkey.KeyPath, ref.Path).
		With(versionkey.KeyVersion, strconv.Itoa(saved.Version))

	http.Redirect(w, r, target.URL("/"), http.StatusSeeOther)
}

func (st *state) saveDoc(ref docRef, content string, note string) (version.Saved, error) {
	name := st.contextName()
	kind := st.meta.Kind
	if kind == "" {
		kind = "site"
	}

	var store db.VersionStore
	var runContextID int64
	if st.repo != nil {
		rc, err := st.repo.EnsureRunContext(st.ctx, name, kind)
		if err != nil {
			return version.Saved{}, err
		}

		runContextID = rc.ID
		store = st.repo
	}

	svc, err := version.New(version.Params{
		Root:         st.root,
		Store:        store,
		RunContextID: runContextID,
		Context:      name,
		Kind:         kind,
	})
	if err != nil {
		return version.Saved{}, err
	}

	from := atoi(keyGet(st.params.Key, versionkey.KeyVersion))
	if from == 0 && ref.Entry != nil {
		from = ref.Entry.Head
	}

	data := map[string]string{
		versionkey.KeyBy:   "view",
		versionkey.KeyFrom: strconv.Itoa(from),
	}
	if note != "" {
		runes := []rune(note)
		data["note"] = string(runes[:min(len(runes), 200)])
	}

	metaKey, err := versionkey.New(data)
	if err != nil {
		return version.Saved{}, err
	}

	var flowRunID int64
	if st.hasRun {
		flowRunID = st.run.ID
	}

	return svc.Save(version.SaveParams{
		Path:      ref.Path,
		Content:   content,
		Step:      ref.Step,
		Kind:      ref.Kind,
		FlowRunID: flowRunID,
		Meta:      metaKey,
	})
}
