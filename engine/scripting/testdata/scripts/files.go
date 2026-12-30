package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// stock has references in every way that a field can hold them.
type stock struct {
	One  script.TemplateRef
	Many []script.TemplateRef
	In   []struct{ Noise script.SoundRef }
}

type Filer struct {
	One    script.TemplateRef
	Many   []script.TemplateRef
	ByName map[string]script.SoundRef
	ByFile map[script.SoundRef]int
	Noise  script.SoundRef
	Level  script.SceneRef
	Stock  script.Ref[stock]
	state  kept
}

type kept struct {
	Last script.TemplateRef
	All  []script.SoundRef
	Map  map[script.SceneRef]int
}

func init() {
	script.RegisterData("stock", func() stock { return stock{} })
	script.Register(func() script.Script { return &Filer{} })
}

func (f *Filer) ScriptName() string { return "Filer" }

func (f *Filer) SaveState() ([]byte, error)  { return script.Encode(f.state) }
func (f *Filer) LoadState(data []byte) error { return script.Decode(data, &f.state) }

func kindOf(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case script.TemplateRef:
		return "template"
	case script.SoundRef:
		return "sound"
	}
	return "other"
}

func (f *Filer) Update(ctx script.Context, dt float64) {
	ctx.Log(fmt.Sprintf("%s %v %q", f.One, f.Many, f.One))
	ctx.Log(fmt.Sprint(len(f.Many), f.ByName["a"], f.ByFile[f.Noise], f.One.IsSet(), script.TemplateRef{}.IsSet()))
	ctx.Log(fmt.Sprint(kindOf(f.One), " ", kindOf(f.One.String()), " ", kindOf(f.Noise)))
	s, ok := f.Stock.Get()
	ctx.Log(fmt.Sprint(ok, s, s.One == f.One, s.Many[0] == f.One))
	ctx.Log(fmt.Sprint(f.state.Last, f.state.All, f.state.Map[f.Level], f.state.Last == f.One))
	f.state = kept{Last: f.One, All: []script.SoundRef{f.Noise}, Map: map[script.SceneRef]int{f.Level: 2}}
	ctx.Spawn(f.One, script.Vec2{})
}
