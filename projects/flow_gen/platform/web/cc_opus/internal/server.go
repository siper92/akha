package internal

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
)

//go:embed templates/*.html
var templatesFS embed.FS

// Options is the resolved server configuration (flags > env > config file).
type Options struct {
	Port     int
	EnvDir   string
	AssetDir string
	Title    string
	Debug    bool
}

// App holds the server dependencies.
type App struct {
	opts Options
	src  Source
}

// Serve runs the web UI until ctx is cancelled.
func Serve(ctx context.Context, opts Options) error {
	pages, err := loadPages()
	if err != nil {
		return err
	}

	if !opts.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	app := &App{opts: opts, src: NewDemoSource(opts.EnvDir)}
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", opts.Port),
		Handler:           app.router(pages),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("flow ui: env=%s on http://localhost:%d", opts.EnvDir, opts.Port)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

func (a *App) router(pages Pages) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.HTMLRender = pages

	r.Static("/asset", a.opts.AssetDir)

	r.GET("/", a.home)
	flow := r.Group("/flow/:run")
	{
		flow.GET("", a.flow)
		flow.GET("/step/:step", a.step)
		flow.GET("/step/:step/stories", a.stories)
		flow.GET("/step/:step/tasks", a.tasks)
		flow.GET("/step/:step/metrics", a.metrics)
		flow.GET("/file/*path", a.file)
	}
	r.NoRoute(a.notFound)

	return r
}

// =============================================================================
// Handlers
// =============================================================================

func (a *App) home(c *gin.Context) {
	runs, err := a.src.Runs()
	if err != nil {
		a.fail(c, err)
		return
	}

	c.HTML(http.StatusOK, "home", HomePage{
		Page:  a.page("Flow runs"),
		Runs:  runs,
		Stats: summarize(runs),
	})
}

func (a *App) flow(c *gin.Context) {
	run, err := a.src.Run(c.Param("run"))
	if err != nil {
		a.fail(c, err)
		return
	}

	data := FlowPage{
		Page: a.page(run.ID, Crumb{Label: "Runs", Href: "/"}, Crumb{Label: run.ID}),
		Run:  *run,
		Rail: rail(run.Steps, ""),
	}
	for i := range run.Steps {
		if run.Steps[i].HasWork() {
			s := run.Steps[i]
			data.Implement = &s
		}
	}

	c.HTML(http.StatusOK, "flow", data)
}

func (a *App) step(c *gin.Context) {
	frame, detail, err := a.stepFrame(c, TabOverview)
	if err != nil {
		a.fail(c, err)
		return
	}

	c.HTML(http.StatusOK, "step", StepPage{StepFrame: frame, Detail: *detail})
}

func (a *App) stories(c *gin.Context) {
	frame, detail, err := a.stepFrame(c, TabStories)
	if err != nil || !detail.HasWork() {
		a.fail(c, errOr(err, ErrNotFound))
		return
	}

	c.HTML(http.StatusOK, "stories", StoriesPage{StepFrame: frame, Stories: detail.Stories})
}

func (a *App) tasks(c *gin.Context) {
	frame, detail, err := a.stepFrame(c, TabTasks)
	if err != nil || !detail.HasWork() {
		a.fail(c, errOr(err, ErrNotFound))
		return
	}

	c.HTML(http.StatusOK, "tasks", TasksPage{
		StepFrame: frame,
		Tasks:     detail.AllTasks(),
		Counts:    detail.StatusCounts(),
	})
}

func (a *App) metrics(c *gin.Context) {
	frame, detail, err := a.stepFrame(c, TabMetrics)
	if err != nil {
		a.fail(c, err)
		return
	}

	c.HTML(http.StatusOK, "metrics", MetricsPage{
		StepFrame: frame,
		Usage:     detail.Usage,
		TokenBars: detail.TokenBars(),
		TaskBars:  detail.TaskBars(),
		Events:    detail.Events,
	})
}

func (a *App) file(c *gin.Context) {
	run, err := a.src.Run(c.Param("run"))
	if err != nil {
		a.fail(c, err)
		return
	}
	doc, err := a.src.File(run.ID, strings.TrimPrefix(c.Param("path"), "/"))
	if err != nil {
		a.fail(c, err)
		return
	}

	c.HTML(http.StatusOK, "file", FilePage{
		Page: a.page(doc.Name()+" · "+run.ID,
			Crumb{Label: "Runs", Href: "/"},
			Crumb{Label: run.ID, Href: run.Href()},
			Crumb{Label: doc.Path},
		),
		Run:  run.RunSummary,
		File: *doc,
	})
}

func (a *App) notFound(c *gin.Context) {
	c.HTML(http.StatusNotFound, "error", ErrorPage{
		Page:    a.page("Not found", Crumb{Label: "Runs", Href: "/"}, Crumb{Label: "Not found"}),
		Code:    http.StatusNotFound,
		Message: "Nothing lives at " + c.Request.URL.Path,
	})
}

// =============================================================================
// Handler helpers
// =============================================================================

func (a *App) stepFrame(c *gin.Context, tab StepTab) (StepFrame, *StepDetail, error) {
	run, err := a.src.Run(c.Param("run"))
	if err != nil {
		return StepFrame{}, nil, err
	}
	detail, err := a.src.Step(run.ID, c.Param("step"))
	if err != nil {
		return StepFrame{}, nil, err
	}

	crumbs := []Crumb{{Label: "Runs", Href: "/"}, {Label: run.ID, Href: run.Href()}}
	if tab == TabOverview {
		crumbs = append(crumbs, Crumb{Label: detail.Title()})
	} else {
		crumbs = append(crumbs, Crumb{Label: detail.Title(), Href: detail.Href()}, Crumb{Label: tab.Label()})
	}

	return StepFrame{
		Page: a.page(detail.Title()+" · "+run.ID, crumbs...),
		Run:  run.RunSummary,
		Step: detail.StepSummary,
		Rail: rail(run.Steps, detail.Name),
		Tab:  tab,
		Tabs: detail.Tabs(tab),
	}, detail, nil
}

func (a *App) page(title string, crumbs ...Crumb) Page {
	return Page{Title: title, AppTitle: a.opts.Title, EnvDir: a.opts.EnvDir, Crumbs: crumbs}
}

func (a *App) fail(c *gin.Context, err error) {
	if errors.Is(err, ErrNotFound) {
		a.notFound(c)
		return
	}

	_ = c.Error(err)
	c.HTML(http.StatusInternalServerError, "error", ErrorPage{
		Page:    a.page("Error", Crumb{Label: "Runs", Href: "/"}, Crumb{Label: "Error"}),
		Code:    http.StatusInternalServerError,
		Message: err.Error(),
	})
}

func errOr(err, fallback error) error {
	if err != nil {
		return err
	}
	return fallback
}

// =============================================================================
// Templates — gin HTMLRender with one template set per page
// =============================================================================

var pageNames = []string{"home", "flow", "step", "stories", "tasks", "metrics", "file", "error"}

var funcs = template.FuncMap{
	"clock":   fmtClock,
	"dur":     fmtDuration,
	"num":     fmtInt,
	"compact": fmtCompact,
	"usd":     fmtUSD,
}

// Pages implements gin's render.HTMLRender. Each page is parsed together with
// layout + partials and rendered through the "layout" template, which pulls
// in the page's "content" block.
type Pages map[string]*template.Template

func (p Pages) Instance(name string, data any) render.Render {
	t, ok := p[name]
	if !ok {
		return errRender{fmt.Errorf("unknown page %q", name)}
	}
	return render.HTML{Template: t, Name: "layout", Data: data}
}

func loadPages() (Pages, error) {
	pages := make(Pages, len(pageNames))
	for _, name := range pageNames {
		t, err := template.New(name).Funcs(funcs).ParseFS(templatesFS,
			"templates/layout.html",
			"templates/partials.html",
			"templates/"+name+".html",
		)
		if err != nil {
			return nil, fmt.Errorf("parse template %s: %w", name, err)
		}
		pages[name] = t
	}
	return pages, nil
}

// errRender reports a render setup error (e.g. unknown page) through gin.
type errRender struct{ err error }

func (e errRender) Render(http.ResponseWriter) error { return e.err }

func (e errRender) WriteContentType(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
}
