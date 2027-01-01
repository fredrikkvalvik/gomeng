package editortest

import (
	"regexp"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/project"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// This file is about scripts that are only in the project's files, such as one that the editor
// has made. Nothing compiles those in a test, so for the Game here they have no fields.

var scriptName = regexp.MustCompile(`ScriptName\(\) string \{ return "([^"]+)" \}`)

// loadScripts finds out which scripts there are now, and returns what a game says about them.
func (r *run) loadScripts(dir paths.OnDisk) ([]protocol.Message, error) {
	names, err := r.host.Names()
	if err != nil {
		return nil, err
	}
	types, err := r.types()
	if err != nil {
		return nil, err
	}
	r.written = nil
	err = project.WalkCode(dir, func(file paths.InGame, code []byte) error {
		for _, found := range scriptName.FindAllSubmatch(code, -1) {
			if name := api.NewScriptName(string(found[1])); !slices.Contains(names, name) && file.IsIn(filekind.ScriptDir) {
				r.written = append(r.written, name)
				types.Scripts = append(types.Scripts, api.ScriptType{Name: name})
			}
		}
		return nil
	})
	names = slices.Sorted(slices.Values(append(names, r.written...)))
	return []protocol.Message{protocol.Scripts{Names: names}, protocol.Types{Types: types}}, err
}

// types returns the types that a game has: its own, and those of the engine.
func (r *run) types() (api.Types, error) {
	types, err := r.host.Types()
	if err != nil {
		return types, err
	}
	types.Components = api.ComponentTypes()
	types.Overlays = []api.OverlayType{{Name: "Areas", Components: []api.ComponentName{api.AreaComponent, api.ButtonComponent}}, {Name: "Hidden"}}
	for _, s := range types.Scripts {
		if s.Overlay {
			types.Overlays = append(types.Overlays, api.OverlayType{Name: string(s.Name), Script: true})
		}
	}
	slices.SortFunc(types.Overlays, func(a, b api.OverlayType) int { return strings.Compare(a.Name, b.Name) })
	return types, data.AddSettings(&types)
}

func (r *run) isWritten(c *scene.Component) bool {
	of, ok := c.Data.(*scene.Script)
	return ok && slices.Contains(r.written, of.Name)
}

// Reload makes the game load its scripts again, as a real one does by itself a moment after one
// of their files has changed. If they have a problem, it goes on with those from before.
// TestTheRealGame in editor/session does this with a real one.
func (g *Game) Reload(problem string) {
	g.t.Helper()
	g.now(func(r *run) {
		if problem != "" {
			names, err := r.host.Names()
			if err != nil {
				g.t.Fatal("reload: ", err)
			}
			names = slices.Sorted(slices.Values(append(names, r.written...)))
			g.send(r, []protocol.Message{protocol.Scripts{Problem: problem, Names: names}})
			return
		}
		news, err := r.loadScripts(g.dir)
		if err != nil {
			g.t.Fatal("reload: ", err)
		}
		g.send(r, news)
	})
	g.settle()
}
