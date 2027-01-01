package ui

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

type lampLit struct{ room int }

func (lampLit) happened() {}

// lamp hears of events as a feature does.
type lamp struct{ rooms []int }

func (l *lamp) lit(e lampLit) error { l.rooms = append(l.rooms, e.room); return nil }

func TestSendTellsTheListenersInOrder(t *testing.T) {
	m, l, heard := newModel(), &lamp{}, []string{}
	m.listen(l.lit)
	m.listen(func(ProjectOpened) error { heard = append(heard, "project"); return nil })
	m.listen(func(Event) error { heard = append(heard, "all"); return nil })
	m.listen(func(lampLit) error { heard = append(heard, "lamp"); return nil })
	m.send(lampLit{room: 3})
	assert.Equal(t, []int{3}, l.rooms)
	assert.Equal(t, []string{"all", "lamp"}, heard)
}

func TestAListenerThatFailsDoesNotKeepOthersFromHearing(t *testing.T) {
	m, l := newModel(), &lamp{}
	var faults []string
	m.fault = func(text string) { faults = append(faults, text) }
	m.listen(func(lampLit) error { return errors.Join(errors.New("no bulb"), errors.New("no power")) })
	m.listen((&socket{}).lit)
	m.listen(l.lit)
	m.send(lampLit{room: 1})
	assert.Equal(t, []int{1}, l.rooms)
	require.Len(t, faults, 3, "each error has a line")
	assert.Regexp(t, `^no bulb \(ui\.TestAListener.*, ui\.lampLit\)$`, faults[0])
	assert.Regexp(t, `^no power `, faults[1])
	assert.Equal(t, "panic: a spark (ui.(*socket).lit, ui.lampLit)", faults[2])
}

// So that tests in editortest fail then.
func TestAFailedListenerIsToldOutside(t *testing.T) {
	temp := func() paths.OnDisk { return paths.OnDisk(t.TempDir()) }
	var faults []string
	m := NewWindow(Outside{Folders: settings.Folders{Settings: temp(), State: temp()}, Fault: func(text string) { faults = append(faults, text) }}).m
	m.listen((&socket{}).lit)
	m.send(lampLit{})
	assert.Equal(t, []string{"panic: a spark (ui.(*socket).lit, ui.lampLit)"}, faults)
}

type socket struct{}

func (*socket) lit(lampLit) error { panic("a spark") }

func TestInBackground(t *testing.T) {
	for name, test := range map[string]struct {
		meanwhile func(m *model)
		wanted    bool
	}{
		"nothing else happens":   {func(*model) {}, true},
		"another project opens":  {func(m *model) { m.connect(noProject{}) }, false},
		"the window has closed":  {func(m *model) { m.ui.Load().Close() }, false},
		"another window is used": {func(m *model) { m.wake() }, true},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				m, done, result := newModel(), make(chan int), 0
				m.ui.Store(fluidui.NewUI())
				m.inBackground(func() int { return <-done }, func(r int) { result = r })
				test.meanwhile(m)
				done <- 7
				synctest.Wait()
				assert.Zero(t, result, "it waits for the thread of the window")
				m.ui.Load().Flush()
				assert.Equal(t, test.wanted, result == 7)
			})
		})
	}
}

// Without a listener, whoever sends an event believes that something comes of it.
func TestEveryEventHasAListener(t *testing.T) {
	var events []string
	takes, listening := map[string][]string{}, map[string]bool{} // the functions of each name, by their first parameter
	nameIn := func(e ast.Expr) string {
		switch e := e.(type) {
		case *ast.Ident:
			return e.Name
		case *ast.SelectorExpr:
			return e.Sel.Name
		}
		return ""
	}
	first := func(f *ast.FuncType) string {
		if len(f.Params.List) == 0 {
			return ""
		}
		return nameIn(f.Params.List[0].Type)
	}
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	for _, path := range files {
		if matched, _ := filepath.Match("*_test.go", path); matched {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		require.NoError(t, err)
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				takes[n.Name.Name] = append(takes[n.Name.Name], first(n.Type))
				if n.Name.Name == "happened" && n.Recv != nil {
					events = append(events, nameIn(n.Recv.List[0].Type))
				}
			case *ast.CallExpr:
				if nameIn(n.Fun) == "listen" && len(n.Args) == 1 {
					if f, ok := n.Args[0].(*ast.FuncLit); ok {
						takes["a literal"] = append(takes["a literal"], first(f.Type))
						listening["a literal"] = true
					}
					listening[nameIn(n.Args[0])] = true
				}
			}
			return true
		})
	}
	heard := map[string]bool{}
	for name := range listening {
		for _, event := range takes[name] {
			heard[event] = true
		}
	}
	assert.NotEmpty(t, events)
	for _, event := range events {
		assert.True(t, heard[event], "nobody listens to %s", event)
	}
}
