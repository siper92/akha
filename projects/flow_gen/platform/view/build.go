package view

import (
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/versionkey"
	"github.com/siper92/akha/projects/flow_gen/internal/view/nav"
)

const (
	stepImplement = "implement"
	maxResults    = 200
	maxBody       = 240
)

func clip(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= maxBody {
		return s
	}

	return string(r[:maxBody]) + "..."
}

func (st *state) stepURL(id string) string {
	return st.params.Keep().With(versionkey.KeyStep, id).URL("/")
}

func (st *state) storyURL(id int64) string {
	return st.params.Keep().
		With(versionkey.KeyStep, stepImplement).
		With(versionkey.KeyStory, strconv.FormatInt(id, 10)).
		URL("/")
}

func (st *state) treeURL() string {
	return st.params.Keep().With(keyDoc, "tree").URL("/")
}

func (st *state) storyLabel(id int64) string {
	return "story " + strconv.FormatInt(id, 10)
}

func (st *state) base(title string, cur string) base {
	b := base{
		Title:     title,
		Run:       st.params.Run,
		Context:   st.contextName(),
		Query:     st.params.Query,
		FilterKey: keyString(st.params.Filter),
	}

	story := keyGet(st.params.Key, versionkey.KeyStory)

	for _, s := range st.stepList {
		item := menuItem{Name: s.ID, URL: st.stepURL(s.ID), Active: s.ID == cur}
		if s.Head > 0 {
			item.Count = "v" + strconv.Itoa(s.Head)
		}

		if s.ID == stepImplement {
			for _, sy := range st.storyList {
				item.Subs = append(item.Subs, menuSub{
					ID:     st.storyLabel(sy.ID),
					Note:   sy.StoryName,
					URL:    st.storyURL(sy.ID),
					Active: cur == stepImplement && story == strconv.FormatInt(sy.ID, 10),
				})
			}
		}

		b.Menu = append(b.Menu, item)
	}

	b.Menu = append(b.Menu, menuItem{
		Name:   "folder",
		URL:    st.treeURL(),
		Active: keyGet(st.params.Key, keyDoc) == "tree",
	})

	return b
}

func (st *state) stepRows(cur string) []stepRow {
	story := keyGet(st.params.Key, versionkey.KeyStory)

	rows := make([]stepRow, 0, len(st.stepList))
	for _, s := range st.stepList {
		meta := "no versions"
		if s.Versions > 0 {
			meta = fmt.Sprintf("%d versions, head v%d", s.Versions, s.Head)
		}

		row := stepRow{
			Name:        s.ID,
			URL:         st.stepURL(s.ID),
			Status:      s.Status,
			StatusClass: statusClass(s.Status),
			Meta:        meta,
			Active:      s.ID == cur,
		}

		if s.ID == stepImplement {
			for _, sy := range st.storyList {
				row.Children = append(row.Children, childRow{
					Label:  st.storyLabel(sy.ID),
					Note:   sy.StoryName,
					URL:    st.storyURL(sy.ID),
					Active: cur == stepImplement && story == strconv.FormatInt(sy.ID, 10),
				})
			}
		}

		rows = append(rows, row)
	}

	return rows
}

func (st *state) cards(p nav.Params) (cardsView, error) {
	if st.repo == nil || !st.hasRun {
		return cardsView{}, nil
	}

	q := st.repo.Queries()
	storyID := keyGet(p.Key, versionkey.KeyStory)

	if storyID == "" {
		cv := cardsView{Show: true}
		for _, sy := range st.storyList {
			tasks, err := q.ListFlowTasksByStory(st.ctx, sy.ID)
			if err != nil {
				return cardsView{}, fmt.Errorf("tasks: %w", err)
			}

			cv.Items = append(cv.Items, card{
				Title: fmt.Sprintf("%s: %s", st.storyLabel(sy.ID), sy.StoryName),
				URL:   st.storyURL(sy.ID),
				Meta:  fmt.Sprintf("%d tasks", len(tasks)),
				Body:  clip(sy.StoryAim),
				Story: true,
			})
		}

		return cv, nil
	}

	cv := cardsView{Show: true}
	for _, sy := range st.storyList {
		if strconv.FormatInt(sy.ID, 10) != storyID {
			continue
		}

		cv.Items = append(cv.Items, card{
			Title: fmt.Sprintf("%s: %s", st.storyLabel(sy.ID), sy.StoryName),
			Meta:  clip(sy.StoryAim),
			Body:  clip(sy.StoryDefinition),
			Story: true,
		})

		tasks, err := q.ListFlowTasksByStory(st.ctx, sy.ID)
		if err != nil {
			return cardsView{}, fmt.Errorf("tasks: %w", err)
		}

		active := keyGet(p.Filter, versionkey.KeyStatus)
		cv.Filters = append(cv.Filters, linkItem{Label: "all", URL: p.WithoutFilter(versionkey.KeyStatus).URL("/"), Active: active == ""})
		for _, status := range []string{"pending", "running", "done", "failed"} {
			cv.Filters = append(cv.Filters, linkItem{
				Label:  status,
				URL:    p.WithFilter(versionkey.KeyStatus, status).URL("/"),
				Active: active == status,
			})
		}

		for _, t := range tasks {
			status := normStatus(t.TaskStatus)
			if status == "" {
				status = "pending"
			}

			if active != "" && status != active {
				continue
			}

			body := clip(t.TaskDefinition)
			if t.Error != "" {
				body = clip(t.Error)
			}

			cv.Items = append(cv.Items, card{
				Title:       fmt.Sprintf("Task %d: %s", t.ID, t.TaskName),
				Status:      status,
				StatusClass: statusClass(status),
				Meta:        fmt.Sprintf("attempts %d", t.Attempts),
				Body:        body,
			})
		}
	}

	return cv, nil
}

func (st *state) fileResult(p string, version int64, meta string) searchResult {
	title := path.Base(p)
	target := st.params.Keep().With(versionkey.KeyPath, p)
	if version > 0 {
		title += " v" + strconv.FormatInt(version, 10)
		target = target.With(versionkey.KeyVersion, strconv.FormatInt(version, 10))
	}

	return searchResult{Title: title, Path: p, Meta: meta, URL: target.URL("/")}
}

func (st *state) search(q string) ([]searchResult, error) {
	needle := strings.ToLower(q)
	has := func(s string) bool { return strings.Contains(strings.ToLower(s), needle) }

	seen := map[string]bool{}
	var out []searchResult
	add := func(r searchResult) {
		if len(out) >= maxResults || seen[r.URL] {
			return
		}

		seen[r.URL] = true
		out = append(out, r)
	}

	for _, f := range st.meta.Files {
		if !safePath(f.Path) {
			continue
		}

		for _, v := range slices.Backward(f.Versions) {
			if has(f.Path) || has(v.Meta) || has(v.Key) {
				add(st.fileResult(f.Path, int64(v.Version), v.Meta))
			}
		}
	}

	for _, p := range st.fileList {
		if _, versioned := st.meta.Entry(p); !versioned && has(p) {
			add(st.fileResult(p, 0, ""))
		}
	}

	for _, s := range st.stepList {
		if has(s.ID) {
			add(searchResult{Title: s.ID, Meta: "step", URL: st.stepURL(s.ID)})
		}
	}

	if st.repo == nil {
		return out, nil
	}

	rows, err := st.repo.Queries().ViewSearchVersions(st.ctx, "%"+q+"%")
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	for _, row := range rows {
		if safePath(row.Path) {
			add(st.fileResult(row.Path, row.Version, row.Meta))
		}
	}

	if !st.hasRun {
		return out, nil
	}

	for _, sy := range st.storyList {
		if has(sy.StoryName) || has(sy.StoryDefinition) || has(sy.StoryAim) {
			add(searchResult{Title: st.storyLabel(sy.ID) + ": " + sy.StoryName, Meta: clip(sy.StoryAim), URL: st.storyURL(sy.ID)})
		}

		tasks, err := st.repo.Queries().ListFlowTasksByStory(st.ctx, sy.ID)
		if err != nil {
			return nil, fmt.Errorf("tasks: %w", err)
		}

		for _, t := range tasks {
			if has(t.TaskName) || has(t.TaskDefinition) {
				add(searchResult{
					Title: fmt.Sprintf("Task %d: %s", t.ID, t.TaskName),
					Meta:  st.storyLabel(sy.ID) + " - " + normStatus(t.TaskStatus),
					URL:   st.storyURL(sy.ID),
				})
			}
		}
	}

	return out, nil
}
