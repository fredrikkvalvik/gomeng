package script

import (
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// In a dev build there are two copies of this package. Compiled packages register what they
// have in the compiled one, and the scripts of the game in the interpreted one, which takes
// over the rest here, before any script registers something. In a release both are the same.
func init() { takeOver(api.FromPackages()) }

func takeOver(all api.Brought) {
	for _, d := range all.Data {
		addTable(&dataTable{name: d.Name, typ: d.Type, brought: true, fresh: d.Fresh, entry: d.Entry})
	}
	for _, b := range all.Blocks {
		addBlock(block{name: b.Name, typ: b.Type, fresh: b.Fresh})
	}
	for _, t := range all.Tools {
		tools[t.Of] = append(tools[t.Of], toolType{ToolType: t.ToolType, typ: t.Of, brought: t.Run})
	}
	for _, w := range all.Workbenches {
		workbenches[w.Of] = workbenchType{
			toolType: toolType{ToolType: w.ToolType, typ: w.Of, brought: w.Run},
			modes:    w.Modes, panels: w.Panels, commands: w.Commands,
		}
	}
	for _, p := range all.Previews {
		previews[p.Of] = &previewType{start: p.Start}
	}
}

// Bring returns what the packages have registered that call Compile. The program of a dev build
// also has the scripts of the game in it, as they were when it was built, and those do not
// count. Only the engine calls it.
func Bring() (all api.Brought) {
	for _, t := range dataTables {
		if api.IsFromCompiled(t.by) {
			all.Data = append(all.Data, api.BroughtData{Name: t.name, Type: t.typ, Fresh: t.fresh, Entry: t.entry})
		}
	}
	for _, b := range blocks {
		if api.IsFromCompiled(b.by) {
			all.Blocks = append(all.Blocks, api.BroughtBlock{Name: b.name, Type: b.typ, Fresh: b.fresh})
		}
	}
	for typ, some := range tools {
		for _, t := range some {
			if api.IsFromCompiled(t.by) {
				all.Tools = append(all.Tools, api.BroughtTool{ToolType: t.ToolType, Of: typ, Run: runTool})
			}
		}
	}
	for typ, w := range workbenches {
		if api.IsFromCompiled(w.by) {
			all.Workbenches = append(all.Workbenches, api.BroughtWorkbench{WorkbenchType: *workbenchOf(typ), Of: typ, Run: runTool})
		}
	}
	for typ, p := range previews {
		if api.IsFromCompiled(p.by) {
			all.Previews = append(all.Previews, api.BroughtPreview{Of: typ, Start: startPreview})
		}
	}
	for name, create := range registry {
		if api.IsFromCompiled(create) {
			all.Scripts = append(all.Scripts, name)
		}
	}
	return all
}

// The preview of a compiled package has two scripts. The one that the engine knows is in the
// host of the scripts, and each time that it starts or updates, runThere lets the same script in
// the compiled copy of this package do the work.

// runThere lets the other script go on, with the same fields as this one before and after.
func (p *preview) runThere(dt float64) {
	fields, err := value.Fields(p)
	if err != nil {
		panic(err)
	}
	p.setAll(p.run(dt, fields))
}

func (p *preview) setAll(fields []api.Field) {
	for _, f := range fields {
		if err := value.SetField(p, f.Name, f.Value); err != nil {
			panic(err)
		}
	}
}

// startPreview returns what lets that other script go on.
func startPreview(ctx api.Context) api.PreviewRun {
	p, h := &preview{}, &Host{}
	in := &instance{script: p}
	in.ctx = compiledContext{scriptContext{ctx, h, in}}
	return func(dt float64, fields []api.Field) []api.Field {
		p.setAll(fields)
		if p.show == nil {
			p.Start(in.ctx)
		} else {
			p.Update(in.ctx, dt)
			h.advance(0, in, dt)
		}
		after, err := value.Fields(p)
		if err != nil {
			panic(err)
		}
		return after
	}
}

// compiledContext is for a preview whose scripts are in another host.
type compiledContext struct{ Context }

func (c compiledContext) Send(to EntityRef, message any) { c.Game().Send(to, message) }

func (c compiledContext) Announce(any) {
	panic("the preview of a package that calls script.Compile cannot use Announce: use Send or Show")
}
