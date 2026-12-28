package script

import (
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// previews has a function for each type of data that can be shown by itself.
var previews = map[reflect.Type]func(ctx Context, key string){}

// RegisterPreview lets the editor show the entries of a type of data. Call it from init,
// at most once per type. show makes what there is to see, usually with ctx.Spawn and the
// message that the game sends too. ctx is an entity at the origin of an empty scene, in
// which only the Theme of the global scene counts. Only the editor calls show, for the
// selected entry and again after each change.
func RegisterPreview[T any](show func(ctx Context, entry Ref[T])) {
	typ := typeOf[T]()
	if _, taken := previews[typ]; taken {
		panic(fmt.Sprintf("script: two previews are for %s", typ))
	}
	previews[typ] = func(ctx Context, key string) { show(ctx, Ref[T](key)) }
}

// preview is api.PreviewScript.
type preview struct{ Table, Key string }

func (p *preview) ScriptName() string { return api.PreviewScript }

func (p *preview) Start(ctx Context) {
	for typ, t := range dataTables {
		if show := previews[typ]; t.name == p.Table && show != nil {
			show(ctx, p.Key)
			return
		}
	}
	panic("there is no preview for " + p.Table)
}

func (p *preview) Update(Context, float64) {}
