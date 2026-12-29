package scripts

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// stock has files in every way that a field can hold them.
type stock struct {
	One  script.TemplateName
	Many []script.TemplateName
	In   []struct{ Noise script.SoundFile }
	Own  song
}

type Filer struct {
	One    script.TemplateName
	Many   []script.TemplateName
	ByName map[string]script.SoundFile
	ByFile map[script.SoundFile]int
	Stock  script.Ref[stock]
	state  kept
}

type kept struct {
	Last script.TemplateName
	All  []script.SoundFile
	Map  map[script.SceneName]int
}

func init() {
	script.RegisterData("stock", func() stock { return stock{} })
	script.Register(func() script.Script { return &Filer{One: "enemy"} })
}

func (f *Filer) ScriptName() string { return "Filer" }

func (f *Filer) SaveState() ([]byte, error)  { return script.Encode(f.state) }
func (f *Filer) LoadState(data []byte) error { return script.Decode(data, &f.state) }

func takes(name script.TemplateName) string { return string(name) }

func kindOf(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case script.TemplateName:
		return "template"
	case script.SoundFile:
		return "sound"
	}
	return "other"
}

func (f *Filer) Update(ctx script.Context, dt float64) {
	n := 3
	ctx.Log(fmt.Sprintf("%s %v %q", f.One, f.Many, f.One))
	ctx.Log(fmt.Sprint(len(f.Many), f.ByName["a"], f.ByFile["b.wav"], f.One == "enemy", f.One+"-large"))
	ctx.Log(takes("card") + takes(script.TemplateName("level"+fmt.Sprint(n))) + takes(script.TemplateName(fmt.Sprintf("x%d", n))))
	ctx.Log(fmt.Sprint(strings.HasPrefix(string(f.One), "en"), kindOf(f.One), kindOf(string(f.One)), kindOf(script.SoundFile("a"))))
	t := reflect.TypeOf(f.One)
	ctx.Log(fmt.Sprint(t.Kind(), t.Name(), f.One.FileKind(), reflect.ValueOf(f).Elem().Field(0).String()))
	s, ok := f.Stock.Get()
	ctx.Log(fmt.Sprint(ok, s, s.Own.FileKind()))
	switch f.One {
	case "enemy":
		ctx.Log("is enemy")
	}
	ctx.Log(fmt.Sprint(f.state.Last, f.state.All, f.state.Map["main"]))
	f.state = kept{Last: f.One, All: []script.SoundFile{"a.wav"}, Map: map[script.SceneName]int{"main": 2}}
	ctx.Spawn(f.One, script.Vec2{})
}
