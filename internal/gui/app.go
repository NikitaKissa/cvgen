package gui

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/widget"

	"github.com/NikitaKissa/cvgen/internal/gui/assets"
	"github.com/NikitaKissa/cvgen/internal/gui/ui"
)

// Config holds every dependency of the GUI; nothing global is used.
type Config struct {
	Generator   GeneratorFunc               // required: your CV generator
	Defaults    GenerateRequest             // optional: prefilled form values
	Validate    func(GenerateRequest) error // optional: replaces the default validation
	Open        func(path string) error     // optional: replaces OpenFile
	NewestFirst bool                        // optional: newest tasks on top (default: oldest first)
}

// App is the GUI instance.
type App struct {
	cfg    Config
	th     *ui.Theme
	ctx    context.Context
	cancel context.CancelFunc
	queue  taskQueue

	form      formState
	formList  widget.List
	queueList widget.List
	cards     map[int64]*ui.CardState // UI goroutine only
	openErr   map[int64]string        // UI goroutine only

	invMu      sync.RWMutex
	invalidate func()
}

type formState struct {
	language, position, company, description *ui.Field
	templatePath, stylePath, outputPath      *ui.Field
	generate                                 widget.Clickable
	errMsg                                   string
}

// New creates the GUI.
func New(cfg Config) *App {
	if cfg.Generator == nil {
		cfg.Generator = func(context.Context, GenerateRequest) (string, error) {
			return "", errors.New("no generator configured (gui.Config.Generator is nil)")
		}
	}
	if cfg.Validate == nil {
		cfg.Validate = GenerateRequest.Validate
	}
	if cfg.Open == nil {
		cfg.Open = OpenFile
	}
	a := &App{
		cfg:     cfg,
		th:      ui.NewTheme(),
		cards:   map[int64]*ui.CardState{},
		openErr: map[int64]string{},
	}
	a.ctx, a.cancel = context.WithCancel(context.Background())
	a.formList.Axis = layout.Vertical
	a.queueList.Axis = layout.Vertical

	a.form = formState{
		language:     ui.NewField("Language", "e.g. English", 1),
		position:     ui.NewField("Position", "", 1),
		company:      ui.NewField("Company", "", 1),
		description:  ui.NewField("Description", "Paste the job description here", 30),
		templatePath: ui.NewField("Template Path", "", 1),
		stylePath:    ui.NewField("Style Path", "", 1),
		outputPath:   ui.NewField("Output Path", "", 1),
	}
	d := cfg.Defaults
	a.form.language.SetText(d.Language)
	a.form.position.SetText(d.Position)
	a.form.company.SetText(d.Company)
	a.form.description.SetText(d.Description)
	a.form.templatePath.SetText(d.TemplatePath)
	a.form.stylePath.SetText(d.StylePath)
	a.form.outputPath.SetText(d.OutputPath)
	return a
}

// Tasks returns a snapshot of the queue (safe from any goroutine).
func (a *App) Tasks() []TaskItem { return a.queue.snapshot() }

// Shutdown cancels the context passed to running generators.
func (a *App) Shutdown() { a.cancel() }

// Run drives the window event loop until the window is closed.
func (a *App) Run(w *app.Window) error {
	a.setInvalidate(w.Invalidate)
	defer a.setInvalidate(nil)
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			a.Shutdown()
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			a.layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (a *App) setInvalidate(f func()) {
	a.invMu.Lock()
	a.invalidate = f
	a.invMu.Unlock()
}

func (a *App) requestRedraw() {
	a.invMu.RLock()
	f := a.invalidate
	a.invMu.RUnlock()
	if f != nil {
		f()
	}
}

// ---- generation ----

func (f *formState) request() GenerateRequest {
	t := func(x *ui.Field) string { return strings.TrimSpace(x.Text()) }
	return GenerateRequest{
		Language:     t(f.language),
		Position:     t(f.position),
		Company:      t(f.company),
		Description:  t(f.description),
		TemplatePath: t(f.templatePath),
		StylePath:    t(f.stylePath),
		OutputPath:   t(f.outputPath),
	}
}

// startGeneration is the Generate-button handler: read, validate, enqueue,
// run the generator in a goroutine.
func (a *App) startGeneration() {
	req := a.form.request()
	if err := a.cfg.Validate(req); err != nil {
		a.form.errMsg = err.Error()
		return
	}
	a.form.errMsg = ""
	task := a.queue.add(req)
	go a.runTask(task.ID, req)
}

func (a *App) runTask(id int64, req GenerateRequest) {
	path, err := a.callGenerator(req)
	if err != nil {
		a.queue.fail(id, err)
	} else {
		if path == "" {
			path = req.OutputPath
		}
		a.queue.complete(id, path)
	}
	a.requestRedraw()
}

func (a *App) callGenerator(req GenerateRequest) (path string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("generator panic: %v\n\n%s", r, debug.Stack())
		}
	}()
	return a.cfg.Generator(a.ctx, req)
}

// ---- layout ----

func (a *App) layout(gtx layout.Context) layout.Dimensions {
	for a.form.generate.Clicked(gtx) {
		a.startGeneration()
	}
	tasks := a.queue.snapshot()
	for _, t := range tasks {
		if t.Status != StatusGenerated {
			continue
		}
		st := a.cardState(t.ID)
		for st.Open.Clicked(gtx) {
			if err := a.cfg.Open(t.OutputPath); err != nil {
				a.openErr[t.ID] = "Could not open file: " + err.Error()
			} else {
				delete(a.openErr, t.ID)
			}
		}
	}

	paint.Fill(gtx.Ops, a.th.Pal.Bg)
	return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{}.Layout(gtx,
			layout.Flexed(0.42, a.layoutForm),
			layout.Rigid(layout.Spacer{Width: 16}.Layout),
			layout.Flexed(0.58, func(gtx layout.Context) layout.Dimensions { return a.layoutQueue(gtx, tasks) }),
		)
	})
}

func (a *App) cardState(id int64) *ui.CardState {
	st, ok := a.cards[id]
	if !ok {
		st = &ui.CardState{}
		a.cards[id] = st
	}
	return st
}

func (a *App) panel(gtx layout.Context, w layout.Widget) layout.Dimensions {
	gtx.Constraints.Min = gtx.Constraints.Max
	return ui.Surface(gtx, a.th.Pal.Surface, 10, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(16).Layout(gtx, w)
	})
}

func (a *App) layoutForm(gtx layout.Context) layout.Dimensions {
	th, f := a.th, &a.form
	field := func(fl *ui.Field) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions { return fl.Layout(gtx, th) }
	}
	heading := func(s string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions { return ui.Heading(gtx, th, s) }
	}
	items := []layout.Widget{
		heading("Options"),
		ui.VGap(8),
		field(f.language),
		ui.VGap(20),
		ui.Divider(th),
		ui.VGap(20),
		field(f.position),
		ui.VGap(12),
		field(f.company),
		ui.VGap(12),
		field(f.description),
		ui.VGap(20),
		ui.Divider(th),
		ui.VGap(20),
		heading("Generation Options"),
		ui.VGap(8),
		field(f.templatePath),
		ui.VGap(12),
		field(f.stylePath),
		ui.VGap(12),
		field(f.outputPath),
		ui.VGap(16),
		func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return ui.Button(gtx, th, &f.generate, "Generate", assets.Generate, ui.ButtonPrimary)
		},
		func(gtx layout.Context) layout.Dimensions {
			if f.errMsg == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.colorLabel(gtx, f.errMsg, th.Pal.Error)
			})
		},
	}
	return a.panel(gtx, func(gtx layout.Context) layout.Dimensions {
		return a.list(gtx, &a.formList, items)
	})
}

func (a *App) layoutQueue(gtx layout.Context, tasks []TaskItem) layout.Dimensions {
	rows := a.queueRows(tasks)
	return a.panel(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return ui.Heading(gtx, a.th, "Queue") }),
			layout.Rigid(ui.VGap(12)),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return a.list(gtx, &a.queueList, rows)
			}),
		)
	})
}

func (a *App) list(gtx layout.Context, l *widget.List, items []layout.Widget) layout.Dimensions {
	return ui.MaterialList(gtx, a.th, l, len(items), func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Inset{Right: 12}.Layout(gtx, items[i]) // room for the scrollbar
	})
}

func (a *App) colorLabel(gtx layout.Context, s string, c color.NRGBA) layout.Dimensions {
	return ui.ColorLabel(gtx, a.th, s, c)
}

func (a *App) queueRows(tasks []TaskItem) []layout.Widget {
	pal := a.th.Pal
	sections := []struct {
		status      TaskStatus
		title, icon string
		col         color.NRGBA
		empty       string
	}{
		{StatusPending, "Pending", assets.Pending, pal.Pending, "No tasks in progress"},
		{StatusError, "Error", assets.Error, pal.Error, "No errors"},
		{StatusGenerated, "Generated", assets.Generated, pal.Success, "Nothing generated yet"},
	}
	var rows []layout.Widget
	for si, sec := range sections {
		sec := sec
		var items []TaskItem
		for _, t := range tasks {
			if t.Status == sec.status {
				items = append(items, t)
			}
		}
		if a.cfg.NewestFirst {
			for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
				items[i], items[j] = items[j], items[i]
			}
		}
		count := len(items)
		if si > 0 {
			rows = append(rows, ui.VGap(16))
		}
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return ui.SectionHeader(gtx, a.th, sec.title, sec.icon, sec.col, count)
			})
		})
		if count == 0 {
			rows = append(rows, func(gtx layout.Context) layout.Dimensions {
				return ui.EmptyState(gtx, a.th, sec.empty)
			})
		}
		for _, t := range items {
			t := t
			rows = append(rows, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return a.layoutCard(gtx, t)
				})
			})
		}
	}
	return rows
}

func (a *App) layoutCard(gtx layout.Context, t TaskItem) layout.Dimensions {
	d := ui.CardData{Position: t.Request.Position, Company: t.Request.Company}
	switch t.Status {
	case StatusPending:
		d.Meta = "Generating… started " + clock(t.CreatedAt)
		return ui.PendingCard(gtx, a.th, d)
	case StatusError:
		d.Err = t.Err
		d.Meta = "Failed " + clock(t.FinishedAt) + " · took " + took(t)
		return ui.ErrorCard(gtx, a.th, a.cardState(t.ID), d)
	default:
		d.Path = t.OutputPath
		d.Meta = "Finished " + clock(t.FinishedAt) + " · took " + took(t)
		d.Note = a.openErr[t.ID]
		return ui.GeneratedCard(gtx, a.th, a.cardState(t.ID), d)
	}
}

func clock(t time.Time) string { return t.Format("15:04:05") }
func took(t TaskItem) string {
	return t.FinishedAt.Sub(t.CreatedAt).Round(100 * time.Millisecond).String()
}
