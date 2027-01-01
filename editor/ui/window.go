// Package ui is the editor's window. It is the only package that knows
// FluidUI, and it holds no more than what is on screen: the state is in
// session.
package ui

import (
	"fmt"
	"log/slog"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"

	"github.com/fredrikkvalvik/gomeng/editor/player"
	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/project"
)

// Outside is what the window uses of the computer it is on.
type Outside struct {
	System     string           // the name that Go has for it, such as darwin
	Folders    settings.Folders // of the user
	Cache      session.Cache
	Games      session.Games
	NewGame    session.NewGame
	Quit       func()
	PickFolder func() (paths.OnDisk, error)  // for a project to open; paths.Nowhere if the user has cancelled
	PickPlace  func() (paths.OnDisk, error)  // the same for where a new game goes
	ShowFolder func(dir paths.OnDisk) error  // outside the editor
	PlaySound  func(file paths.OnDisk) error // or stop it, if it plays; without a file, stop what plays
	OpenWindow func(Content) SystemWindow
}

// Content is what the editor puts in a window of the system.
type Content struct {
	Title         string
	Width, Height int
	Element       func() fluidui.Element
	// MayClose is asked before the window closes. If the answer is false, the editor closes it
	// later, or not at all.
	MayClose func() bool
}

// SystemWindow is a window of the system.
type SystemWindow interface {
	Focus() // brings it to the front
	HasFocus() bool
	SetTitle(title string)
	Close()
}

// Window is what is in the editor's main window, which opens the others.
type Window struct {
	m        *model
	projects *session.Workspace
}

// NewWindow returns a window without an open project.
func NewWindow(out Outside) *Window {
	m := newModel()
	m.system = out.System
	log := session.NewLog(m.showLog)
	projects := session.NewWorkspace(out.Folders, out.Games, session.Output{Log: log, Changed: m.show, Pictured: m.pictured, PreviewPictured: m.shownEntry.takePreview, ThumbnailDrawn: m.thumbnails.take})
	m.quit, m.pickFolder, m.pickPlace, m.showFolder, m.playSound, m.openWindow = out.Quit, out.PickFolder, out.PickPlace, out.ShowFolder, out.PlaySound, out.OpenWindow
	m.emptyLog, m.note, m.cache = log.Clear, log.Note, out.Cache
	m.settingsOf = projects.SettingsOf
	m.dir.Watch(m.loadSettings)
	m.code.command, m.code.keep = projects.CodeCommand, projects.KeepCodeCommand
	m.updatesUnfocused, m.keepUpdatesUnfocused = projects.UpdateUnfocused, projects.KeepUpdateUnfocused
	m.recentProjects = projects.Recent
	m.newGamesIn = projects.NewGamesIn
	m.makeGame = func(parent paths.OnDisk, name string) (dir paths.OnDisk, note string, err error) {
		return projects.Create(out.NewGame, parent, name)
	}
	m.open = func(dir paths.OnDisk) (controls, error) { return projects.Open(dir) }
	m.recent.Set(projects.Recent())
	return &Window{m: m, projects: projects}
}

// Open opens the game in dir. The window shows what is wrong if it cannot.
func (w *Window) Open(dir paths.OnDisk) { w.m.switchTo(dir) }

// Show opens the main window.
func (w *Window) Show() {
	m := w.m
	window := m.openWindow(Content{Title: m.title.Get(), Width: 1180, Height: 720, Element: m.element, MayClose: w.MayClose})
	m.toFront = window.Focus
	m.title.Watch(func(string) {
		// This waits for the main thread, which may be waiting for the session.
		go func() { window.SetTitle(m.title.Get()) }()
	})
}

// inFront returns the workbench whose window has the focus, or the main one if none has.
func (w *Window) inFront() *workbench {
	for _, other := range w.m.windows() {
		if other.window.HasFocus() {
			return other.workbench
		}
	}
	return w.m.workbench
}

// SetFocused says if any window of the editor has the focus. Until the first call, one has.
func (w *Window) SetFocused(focused bool) {
	w.m.unfocused.Store(!focused)
	w.m.followFocus()
	for _, other := range w.m.windows() {
		if ui := other.workbench.ui.Load(); ui != nil && !other.window.HasFocus() {
			ui.Post(func() { other.workbench.holdView(nil) }) // nobody tells it when Space is up
		}
	}
}

// Command does what an item of the menu bar does, in the window with the focus. It returns
// false if there is no such item.
func (w *Window) Command(label string) bool {
	m := w.inFront()
	items := m.menuItems()
	i := slices.IndexFunc(items, func(c command) bool { return c.label == label })
	if i >= 0 {
		m.fromMenuBar(items[i])
	}
	return i >= 0
}

// MayClose says if the editor can close now. If so, the other windows close. If not, it asks the
// user, and the answer closes it with Quit.
func (w *Window) MayClose() bool { return w.m.mayLeave() }

// Close ends the game of the open project.
func (w *Window) Close() { w.projects.Close() }

// realWindow is a SystemWindow.
type realWindow struct {
	*application.WebviewWindow
	app *application.App
}

func (w realWindow) Focus() { w.WebviewWindow.Focus() }

func (w realWindow) HasFocus() bool {
	now := w.app.Window.Current()
	return now != nil && now.ID() == w.ID()
}

func (w realWindow) SetTitle(title string) { w.WebviewWindow.SetTitle(title) }

// Close does not wait, because it may be called on the thread that has to do it.
func (w realWindow) Close() { go w.WebviewWindow.Close() }

// Run opens the editor on the game in dir, or on no game if that is paths.Nowhere. On macOS it
// does not return.
func Run(dir paths.OnDisk) error {
	folders, err := settings.UserFolders()
	if err != nil {
		return err
	}
	return run(dir, folders, nil)
}

// run is Run with the folders of a user. A driver uses the editor in their place, unless it is
// nil.
func run(dir paths.OnDisk, folders settings.Folders, driver *Driver) error {
	quietTerminal()
	theme, err := loadTheme()
	if err != nil {
		return fmt.Errorf("load the editor's theme: %w", err)
	}
	cache, err := session.UserCache()
	if err != nil {
		return fmt.Errorf("find where to build games: %w", err)
	}
	var (
		app    *application.App
		sounds player.Player
		w      *Window
	)
	// An event only makes it look again: the focus can have gone to another window of the
	// editor, and on Windows also to what is in the same one.
	var focus sync.Mutex
	followFocus := func(*application.WindowEvent) {
		focus.Lock()
		defer focus.Unlock()
		w.SetFocused(slices.ContainsFunc(app.Window.GetAll(), application.Window.IsFocused))
	}
	ask := func(title string, places bool) (paths.OnDisk, error) {
		dir, err := app.Dialog.OpenFile().SetTitle(title).CanChooseDirectories(true).CanCreateDirectories(places).CanChooseFiles(false).PromptForSingleSelection()
		return paths.NewOnDisk(dir), err
	}
	w = NewWindow(Outside{
		System:  runtime.GOOS,
		Folders: folders, Cache: cache, Games: session.FromSource, NewGame: project.New,
		Quit:       func() { app.Quit() },
		PickFolder: func() (paths.OnDisk, error) { return ask("Open Project", false) },
		PickPlace:  func() (paths.OnDisk, error) { return ask("Where to Put the Game", true) },
		ShowFolder: func(dir paths.OnDisk) error { return app.Env.OpenFileManager(string(dir), false) },
		PlaySound:  sounds.Play,
		OpenWindow: func(c Content) SystemWindow {
			if driver != nil {
				c.Element = driver.watched(c.Element)
			}
			win := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
				Title: c.Title, Width: c.Width, Height: c.Height, MinWidth: min(c.Width, 560), MinHeight: 320,
				Content: window.Content(c.Element, window.Theme(theme)), IgnoreMouseEvents: driver != nil,
			})
			win.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
				if !c.MayClose() {
					event.Cancel()
				}
			})
			win.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) { w.m.showMenu() })
			if driver == nil { // it says itself where the focus is
				win.OnWindowEvent(events.Common.WindowFocus, followFocus)
				win.OnWindowEvent(events.Common.WindowLostFocus, followFocus)
			}
			return realWindow{win, app}
		},
	})
	m := w.m
	if dir.IsSet() {
		w.Open(dir)
	}
	app = application.New(application.Options{
		Name:       "Gomeng",
		LogLevel:   slog.LevelWarn, // of Wails itself; nobody needs to know which version it has
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		ShouldQuit: w.MayClose,
		OnShutdown: w.Close,
	})
	app.Menu.Set(menuBar(w.inFront(), m))
	// One at a time, and once more after the last change, or an older menu could be put in place
	// after a newer one. Nobody waits, because this waits for the main thread.
	menus := make(chan struct{}, 1)
	go func() {
		for range menus {
			app.Menu.Set(menuBar(w.inFront(), m))
		}
	}()
	m.showMenu = func() {
		select {
		case menus <- struct{}{}:
		default:
		}
	}
	m.recent.Watch(func([]paths.OnDisk) { m.showMenu() })
	w.Show()
	hearReleases()
	if driver != nil {
		go driver.drive(app, w)
	}
	return app.Run()
}

// loadSettings takes over those of the game in a directory.
func (m *model) loadSettings(dir paths.OnDisk) {
	settings := m.settingsOf(dir)
	m.snapping.keep = settings.KeepSnapping
	m.snapping.load(settings.Snapping())
	m.colorWay.keep = settings.KeepColors
	m.colorWay.now.Set(settings.Colors().Numbers)
	m.panels.follow(settings.LayoutOf("", m.panels.first))
}

const (
	playID     elementID = "play"
	pauseID    elementID = "pause"
	stopID     elementID = "stop"
	runID      elementID = "run"
	openCodeID elementID = "problem-code"
)

func toolbar(m *model) fluidui.Element {
	return fluidui.FlexRow(append([]fluidui.Element{
		iconButton(playID, lucide.Play, "Play", m.play).BindVisible(m.canPlay).BindEnabled(m.running),
		iconButton(pauseID, lucide.Pause, "Pause", m.pause).BindVisible(m.playing),
		iconButton(stopID, lucide.Square, "Stop", m.stop).BindEnabled(m.running),
		iconButton(runID, lucide.RotateCw, "Run the game again", m.run).BindVisible(m.stopped),
		overlaySwitch(m),
	}, slices.Concat(viewSwitch(m), snapControls(m))...)...).Gap(space).Padding(space).Align(fluidui.AlignCenter).NoShrink().BindVisible(m.hasProject)
}

// tips is for every tooltip. It waits, and goes away with the pointer: one that stays open takes
// the click that is meant for the button below it.
var tips = fluidui.TooltipOptions{OpenDelay: new(600 * time.Millisecond), DisableHoverableContent: true}

func iconButton(id elementID, icon lucide.Icon, name string, onClick func()) fluidui.Element {
	return fluidui.Button("").ID(string(id)).Icon(icon.Name()).AccessibleName(name).WithTooltip(name).WithTooltipOptions(tips).
		Variant(fluidui.Ghost).Size(26, rowHeight).OnClick(onClick)
}

func statusBar(m *model) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Text("").ID("status").BindText(m.status).Muted().FontSize(11).Grow(1),
		fluidui.Button("").ID("log-button").BindText(m.logTitle).Variant(fluidui.Ghost).Height(fluidui.Px(rowHeight)).OnClick(func() { m.panels.toggleView(settings.LogView) }).BindVisible(m.hasProject),
		panelButtons(m.workbench),
	).Padding(0, space, 0, 2*space).Align(fluidui.AlignCenter).NoShrink()
}

// problemStrip has a fixed height, so that a long compiler error scrolls
// instead of pushing everything else away.
func problemStrip(m *workbench) fluidui.Element {
	return fluidui.FlexColumn(
		line(),
		fluidui.FlexRow(
			fluidui.ScrollArea(
				fluidui.FlexColumn(
					fluidui.Text("").ID("problem").BindText(m.problem).Tone(fluidui.ToneDestructive),
				).Width(fluidui.Percent(100)).Padding(space, 2*space),
			).ID("problems").Grow(1).Basis(fluidui.Px(0)).Height(fluidui.Percent(100)),
			iconButton(openCodeID, lucide.SquarePen, "Open the code", func() { m.openNamed(m.problem.Get()) }).
				BindVisible(fluidui.Computed(m.problem, func(text string) bool { _, ok := session.CodeIn(text); return ok })),
		).Grow(1).Width(fluidui.Percent(100)).Padding(0, space, 0, 0),
	).ID("problem-strip").Height(fluidui.Px(64)).NoShrink().BindVisible(m.hasProblem)
}

func line() fluidui.Element {
	return fluidui.FlexRow().Height(fluidui.Px(1)).NoShrink().Background(paint(fluidui.ColorBorder))
}

// inspector is a column that is made again when the rows change. A
// fluidui.List would do that by itself, but there Tab cannot leave a row.
func inspector(m *workbench) fluidui.Element { return rowsArea(m, inspectorID, m.rows) }

// rowsArea shows some rows, as the inspector does.
func rowsArea(m *workbench, id elementID, rows *fluidui.Property[[]row]) fluidui.Element {
	return withRows(m, fluidui.ScrollArea().ID(string(id)).Grow(1).Width(fluidui.Percent(100)), id, rows)
}

// withRows puts rows in an element with an ID.
func withRows(m *workbench, area fluidui.Element, id elementID, rows *fluidui.Property[[]row]) fluidui.Element {
	rowsID := string(id + "/rows")
	return bind(area, rows, fluidui.Target[[]row]{
		Name: "rows", OneWay: true,
		Apply: func(ui *fluidui.UI, area *fluidui.Widget, now []row) error {
			// The controls here are about to go.
			if m.dragged != nil && !m.hasElsewhere(m.dragged.f, rows) {
				m.putBackNumber()
			}
			if m.active != nil && !m.hasElsewhere(m.active, rows) {
				m.leaveField()
			}
			if _, exists := ui.Lookup(rowsID); exists {
				if err := ui.Remove(rowsID); err != nil {
					return err
				}
			}
			elements := make([]fluidui.Element, len(now))
			for i, r := range now {
				elements[i] = m.fieldMenu(r, rowElement(m, r))
			}
			return ui.AddChildTree(area.ID, fluidui.FlexColumn(elements...).ID(rowsID).Gap(2).Width(fluidui.Percent(100)))
		},
	})
}

func rowElement(m *workbench, r row) fluidui.Element {
	if element := m.drawn[r.kind]; element != nil {
		return element(r)
	}
	switch r.kind {
	case headerRow:
		return headerElement(m, r)
	case itemsRow:
		m.mu.Lock()
		l := m.lists[r.key]
		m.mu.Unlock()
		return l.element(r)
	case noteRow:
		return lineOf(r, fluidui.Text(r.label).Muted().Truncate().Grow(1))
	case toolRow:
		return toolElement(m, r)
	case toolMenuRow:
		return toolMenu(m, r)
	case toolButtonRow:
		return toolButton(m, r)
	case toolSelectRow:
		return toolSelect(m, r)
	case sectionRow:
		return sectionElement(m, r)
	case problemRow:
		return problemElement(r)
	case groupRow:
		title := []fluidui.Element{wideName(m, fluidui.Text(r.label).Weight(600), r.comment)}
		if r.template.IsSet() {
			title = append(title, followButton(r, m.field(r.key)))
		}
		return lineOf(r, title...)
	case blocksRow:
		return blocksElement(m, r)
	case blockRow:
		return blockElement(m, r)
	case useRow:
		return lineOf(r,
			wideButton(r.key, r.label, func() { m.follow(r.to) }),
			fluidui.Text(r.label).Truncate().Grow(1),
			fluidui.NewIcon(lucide.ArrowRight, fluidui.IconOptions{}).Size(14, 14))
	default:
	}
	f := m.field(r.key)
	parts := []fluidui.Element{rowLabel(m, r)}
	switch r.kind {
	case boolRow:
		parts = append(parts, faded(describedAs(fluidui.Switch().ID(string(r.key+"/on")).AccessibleName(r.label), r.comment).BindChecked(f.on).OnChange(f.commitBool), f.missing))
	case choiceRow:
		menu := describedAs(fluidui.NewNativeSelect(fluidui.NativeSelectProps{Options: r.options, OnChange: f.commitChoice}).ID(string(r.key+"/choice")).AccessibleName(r.label), r.comment)
		parts = append(parts, faded(menu.BindValue(f.chosen).Height(fluidui.Px(rowHeight)).Grow(1).Basis(fluidui.Px(0)), f.missing))
	case referenceRow:
		return referenceElement(m, r, f)
	case spriteRow:
		return spriteElement(m, r, f)
	case curveRow:
		return curveElement(r, f)
	case colorRow:
		return colorElement(m, r, f)
	case toolTextRow:
		return toolText(r, f)
	case readOnlyRow:
		parts = append(parts, faded(fluidui.Text("").ID(string(r.key+valuePart)).BindText(f.inputs[0].text).Truncate().Grow(1), f.missing))
	case vectorRow, vector3Row:
		tones := []fluidui.Tone{fluidui.ToneDestructive, fluidui.ToneSuccess, fluidui.ToneInfo}
		for i := range r.kind.numbers() {
			parts = append(parts, fluidui.Text(axes[i]).Tone(tones[i]).NoShrink(), textField(m, r, f, i))
		}
	default:
		input := textField(m, r, f, 0)
		if r.low < r.high {
			parts = append(parts, sliderElement(r, f))
			input = fluidui.FlexRow(input).Width(fluidui.Px(sliderNumber)).NoShrink()
		}
		parts = append(parts, input)
	}
	if r.template.IsSet() {
		parts = append(parts, followButton(r, f))
	}
	return lineOf(r, parts...)
}

// rowLabel is the name in front of the controls of a row.
func rowLabel(m *workbench, r row) fluidui.Element {
	width := float64(labelWidth)
	if r.inside {
		width -= insideBlock // so that all controls begin at the same place
	}
	label := fluidui.Text(r.label).Muted().Width(fluidui.Px(width))
	if r.kind.numbers() > 0 {
		return explained(m, label.MinWidth(fluidui.Px(leastLabel)).Truncate(), r.comment) // the numbers matter more
	}
	return explained(m, label.NoShrink(), r.comment)
}

// curveElement is a curve as a small picture, and as a large one while it is open.
func curveElement(r row, f *field) fluidui.Element {
	var more []fluidui.Element
	if r.template.IsSet() {
		more = append(more, followButton(r, f))
	}
	line := faded(f.curve.row(r, more...), f.missing)
	if !r.open {
		return line
	}
	return fluidui.FlexColumn(line, f.curve.element()).Width(fluidui.Percent(100)).NoShrink()
}

// fieldMenu puts the menu for a right click around a row, if its value can be taken away.
func (m *workbench) fieldMenu(r row, element fluidui.Element) fluidui.Element {
	if !r.clears {
		return element
	}
	of := thing{kind: aField, field: m.field(r.key)}
	return m.commandMenu(r.key+"/menu", element.Width(fluidui.Percent(100)), func(float64, float64) thing { return of }).
		Width(fluidui.Percent(100)).Grow(0).NoShrink().WithTabStop(func() bool { return false })
}

// lineOf puts the parts of a row next to each other. What is in a block is indented.
func lineOf(r row, parts ...fluidui.Element) fluidui.Element {
	left := 2. * space
	if r.inside {
		left += insideBlock
	}
	return fluidui.FlexRow(parts...).Gap(space).Padding(0, 2*space, 0, left).Align(fluidui.AlignCenter).
		Height(fluidui.Px(rowHeight)).NoShrink()
}

// faded shows an element greyed out while a value is missing.
func faded(e fluidui.Element, missing fluidui.Ref[bool]) fluidui.Element {
	return bind(e, missing, fluidui.Target[bool]{
		Name: "faded", OneWay: true,
		Apply: func(_ *fluidui.UI, w *fluidui.Widget, missing bool) error {
			w.Opacity = nil
			if missing {
				half := 0.5
				w.Opacity = &half
			}
			return nil
		},
	})
}

// wideButton fills the row that it is in. A button centres its text, so this one has
// none, and what is after it in the row lies on top.
func wideButton(id elementID, name string, onClick func()) fluidui.Element {
	edge := fluidui.Px(0)
	return fluidui.Button("").ID(string(id)).AccessibleName(name).Variant(fluidui.Ghost).
		WithFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: edge, Right: edge, Top: edge, Bottom: edge}).OnClick(onClick)
}

// headerElement folds what is below it. more goes to the right of its name.
func headerElement(m *workbench, r row, more ...fluidui.Element) fluidui.Element {
	icon := lucide.ChevronDown
	if r.folded {
		icon = lucide.ChevronRight
	}
	button := describedAs(wideButton(r.key, r.label, func() { m.clickHeader(r) }), r.comment).
		WithTooltip(r.comment).WithTooltipOptions(commentTips).
		WithTabStop(func() bool { return false }) // Tab goes from value to value
	parts := append([]fluidui.Element{
		button,
		fluidui.NewIcon(icon, fluidui.IconOptions{}).Size(14, 14),
		fluidui.Text(r.label).Weight(600).Truncate().Grow(1),
	}, more...)
	return fluidui.FlexRow(parts...).Gap(space).Padding(0, space).Align(fluidui.AlignCenter).Height(fluidui.Px(rowHeight)).NoShrink().
		Background(paint(fluidui.ColorSecondary))
}

// componentHeader is headerElement for a component, or for an entry of a table.
func componentHeader(m *model, r row) fluidui.Element {
	more := overlayButtons(m, r)
	if r.script.IsSet() {
		more = append(more, iconButton(r.key+"/code", lucide.SquarePen, "Open the code of "+string(r.script), func() { m.openScript(r.script) }).
			WithTabStop(func() bool { return false }))
	}
	if r.to != (session.Place{}) {
		name, look := "Open its workbench", fluidui.Ghost
		if r.locked != "" {
			name, look = "Go to "+r.locked, fluidui.Secondary
		}
		more = append(more, iconButton(r.key+"/window", lucide.AppWindow, name, func() { m.openWorkbench(r.to) }).Variant(look).
			WithTabStop(func() bool { return false }))
	}
	if r.component != scene.TransformIndex && !r.readOnly { // every entity has a transform
		more = append(more, iconButton(r.key+"/remove", lucide.X, "Remove "+r.label, func() { m.removeComponent(r) }).
			WithTabStop(func() bool { return false }))
	}
	header := headerElement(m.workbench, r, more...)
	if !r.entity.IsSet() {
		return header
	}
	return tinted(header, m.handledHeader, r.key)
}

// valuePart is the part of a row that shows a value that cannot be changed.
const valuePart elementID = "/value"

func inputID(r row, i int) elementID { return r.key + "/" + elementID(strconv.Itoa(i)) }

// axes are the names of the numbers in a vector.
var axes = []string{"X", "Y", "Z"}

// textField edits input i of a field. An edit counts when the user presses
// Enter or leaves the field; workbench.keyPressed handles the other keys.
func textField(m *workbench, r row, f *field, i int) fluidui.Element {
	in, name := f.inputs[i], r.label
	if r.kind.numbers() > 0 {
		name += " " + axes[i]
	}
	element := describedAs(fluidui.Input().ID(string(inputID(r, i))).AccessibleName(name), r.comment).BindValue(in.text).Grow(1).Basis(fluidui.Px(0))
	if r.kind.numbers() > 0 {
		element = element.Padding(0, space/2).MinWidth(fluidui.Px(leastNumber))
	}
	if f.isNumber() {
		f.letDrag(element.Widget, i)
	}
	element = bind(element, in.hint, fluidui.Target[string]{
		Name: "hint", OneWay: true,
		Apply: func(_ *fluidui.UI, w *fluidui.Widget, hint string) error { w.Placeholder = hint; return nil },
	})
	return bind(element, in.text, fluidui.Target[string]{
		Name:  "commit",
		Apply: func(*fluidui.UI, *fluidui.Widget, string) error { return nil }, // BindValue shows it
		Read: func(ui *fluidui.UI, w *fluidui.Widget, event fluidui.Event) (string, bool) {
			switch event.Type {
			case fluidui.Focus:
				m.enterField(f, i)
				if f.isNumber() {
					f.pointed(ui, w, i)
				}
				if m.tabbed {
					selectAll(ui, elementID(event.ID))
				}
			case fluidui.Commit:
				ui.Blur() // so that the field shows what became of the edit
			case fluidui.Blur:
				f.commitText(i)
				m.leaveField()
				if f.isNumber() {
					w.CursorOverride = &sideways
				}
			}
			return "", false
		},
	})
}

func selectAll(ui *fluidui.UI, id elementID) {
	if w, ok := ui.Lookup(string(id)); ok {
		_ = ui.SetSelection(w.ID, 0, len([]rune(w.Text))) // it fails only for what is not a text field
	}
}

// openView returns the preview if the user is in it, and else the view in the middle, which
// can be nil.
func (m *workbench) openView() *viewControls {
	if ui, preview := m.ui.Load(), m.shownEntry.controls; ui != nil && focusedIn(ui) == preview.id {
		return preview
	}
	return m.surface.view()
}

// inView makes a command for the view that is on screen.
func (m *workbench) inView(do func(*viewControls)) func() {
	return func() {
		if v := m.openView(); v != nil {
			do(v)
			v.of.repaint()
		}
	}
}

// viewAt returns the view that Space is for: the one that has the focus, or the one under
// the pointer while the focus is in the list of the surface. It can be nil.
func (m *workbench) viewAt(ui *fluidui.UI) *viewControls {
	at := focusedIn(ui)
	for _, v := range []*viewControls{m.surface.view(), m.shownEntry.controls} {
		if v != nil && (at == v.id || v.isUnder(ui) && (!at.IsSet() || at == m.surface.list)) {
			return v
		}
	}
	return nil
}

// holdView lets a drag move a view because Space is held, or none with nil.
func (m *workbench) holdView(v *viewControls) {
	if m.holding != nil {
		m.holding.hold(false)
	}
	if m.holding = v; v != nil {
		v.hold(true)
	}
}

// keyPressed returns the handler for shortcuts, and for the keys that mean
// something of their own in a text field. It returns true for a key that needs nothing more.
func (m *workbench) keyPressed(ui *fluidui.UI) func(fluidui.Key, fluidui.Modifiers) bool {
	return func(key fluidui.Key, modifiers fluidui.Modifiers) bool {
		m.tabbed = key == fluidui.KeyTab
		if m.asking() {
			return false
		}
		if key == fluidui.KeyEscape && (m.putBackNumber() || m.active == nil && m.colors.escape()) {
			return true
		}
		if m.pressed(key, modifiers) {
			return true
		}
		if m.keyDown != nil && m.keyDown(ui, key, modifiers) {
			return true
		}
		if v := m.viewAt(ui); key == fluidui.KeySpace && v != nil && modifiers == (fluidui.Modifiers{}) {
			m.holdView(v)
			return true
		}
		if m.active == nil {
			return key == fluidui.KeyEscape && m.leaveSections() // a surface has ended its own things before
		}
		f, i, id := m.active, m.activeInput, focusedIn(ui)
		switch key {
		case fluidui.KeyEscape:
			f.cancel(i)
			ui.Blur()
			return true
		case fluidui.KeyUp, fluidui.KeyDown:
			step := 1.0
			if modifiers.Shift {
				step = 10
			}
			if key == fluidui.KeyDown {
				step = -step
			}
			text, ok := f.stepped(i, step)
			if !ok {
				return f.isNumber()
			}
			// Typing it is the only way to change a text that has focus.
			selectAll(ui, id)
			ui.TextInput(text)
			selectAll(ui, id)
			f.commitText(i)
			return true
		}
		return false
	}
}

// bind connects an element to a value in a way FluidUI has no method for.
func bind[T any](e fluidui.Element, r fluidui.Ref[T], target fluidui.Target[T]) fluidui.Element {
	return whenShown(e, func(ui *fluidui.UI, id string) {
		_, _ = fluidui.Bind(ui, id, r, target) // it fails only if the element is gone already
	})
}

// inFrames lets an element look in every frame of its window if it has to be painted again,
// while it is seen. A surface with an Update of its own, or an OnStep alone, makes FluidUI draw
// the window 60 times a second for ever. With this, the window rests until the user does
// something or wake is called, so what changes the element on another goroutine has to call
// that. moves says if the element needs frames by itself now; nil is never.
func inFrames(e fluidui.Element, changed func(ui *fluidui.UI) bool, moves func() bool) fluidui.Element {
	e.Widget.OnStep = func(ui *fluidui.UI, w *fluidui.Widget) bool { return ui.Visible(w.ID) && changed(ui) }
	e.Widget.OnStepPending = func() bool { return moves != nil && moves() }
	return e
}

// whenShown calls ready once, on the UI thread, when the element is on screen.
func whenShown(e fluidui.Element, ready func(ui *fluidui.UI, id string)) fluidui.Element {
	var once sync.Once
	return e.WithBeforeLayout(func(ui *fluidui.UI, w *fluidui.Widget) {
		once.Do(func() {
			id := w.ID
			ui.Post(func() { ready(ui, id) })
		})
	})
}
