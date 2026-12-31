package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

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
	for name, create := range registry {
		if api.IsFromCompiled(create) {
			all.Scripts = append(all.Scripts, name)
		}
	}
	return all
}
