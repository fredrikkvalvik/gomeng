package scripting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestGizmoTags(t *testing.T) {
	types, err := newHost(t).Types()
	require.NoError(t, err)
	got := map[string]api.Gizmo{}
	note := func(of string, fields []api.FieldShape) {
		for _, f := range fields {
			path := of + "." + string(f.Name)
			if f.Gizmo != "" {
				got[path] = f.Gizmo
			}
			if f.Shape.Kind == api.KindStruct {
				got[path+".Deep"] = types.Structs[f.Shape.Struct].Fields[0].Gizmo
			}
		}
	}
	for _, d := range types.Data {
		if d.Name == "tagged" {
			note("data", types.Structs[d.Struct].Fields)
			for _, f := range types.Structs[d.Struct].Fields {
				if f.Name == "Count" {
					assert.Equal(t, &api.Limits{Least: 1, Most: 9}, f.Limits)
				}
			}
		}
	}
	for _, s := range types.Scripts {
		if s.Name == "Tagged" {
			note("script", s.Fields)
			for _, f := range s.Fields {
				assert.Equal(t, f.Name == "Hums", f.Optional, f.Name)
			}
		}
	}
	assert.Equal(t, map[string]api.Gizmo{
		"data.Range": "radius", "data.Reach": "box", "data.Inside.Deep": "radius",
		"script.Range": "radius", "script.Feet": "point",
	}, got)
	assert.ElementsMatch(t, []string{
		"tagged.Range: the gizmo radius of data is only seen in a preview, see RegisterPreview",
		"tagged.Reach: the gizmo box of data is only seen in a preview, see RegisterPreview",
		"tagged.Wrong: the gizmo radius is for a float64",
		`tagged.Typo: there is no gizmo "radios"`,
		"tagged.Word: only numbers have limits",
		"Tagged.Wrong: the gizmo radius is for a float64",
		"Tagged.Tune: it needs no Ref: use SoundRef",
		"Tagged.Pals: it refers to Tagged, which is not registered as data: call RegisterData for it first",
		"Tagged.Bell: the tag optional can only be true",
		"Tagged.Loud: only a reference can be optional",
		"the workbench Sketch: its modes are only seen on a preview, see RegisterPreview",
	}, types.Problems)
}

func TestFieldsSayWhichStructTheyAreIn(t *testing.T) {
	types, err := newHost(t).Types()
	require.NoError(t, err)
	in := func(at int, field api.FieldName) string {
		for _, f := range types.Structs[at].Fields {
			if f.Name == field {
				return f.In
			}
		}
		return ""
	}
	for _, d := range types.Data {
		switch d.Name {
		case "tagged":
			assert.Equal(t, scriptsPath+".tagged", in(d.Struct, "Range"))
			for _, f := range types.Structs[d.Struct].Fields {
				if f.Name == "Inside" {
					assert.Equal(t, scriptsPath+".tagged:Inside", in(f.Shape.Struct, "Deep"), "it has no name of its own")
				}
			}
		case api.SheetTable:
			assert.Equal(t, "github.com/fredrikkvalvik/gomeng/engine/api.Sheet", in(d.Struct, "Image"))
		default:
		}
	}
}

func TestFilesByType(t *testing.T) {
	types, err := newHost(t).Types()
	require.NoError(t, err)
	got := map[string]api.RefType{}
	note := func(of string, fields []api.FieldShape) {
		for _, f := range fields {
			path := of + "." + string(f.Name)
			if f.Shape.Refers.IsFile() {
				got[path] = f.Shape.Refers.What
			}
			if f.Shape.Item != nil && f.Shape.Item.Refers.IsFile() {
				got[path+"[]"] = f.Shape.Item.Refers.What
			}
		}
	}
	for _, d := range types.Data {
		note(string(d.Name), types.Structs[d.Struct].Fields)
	}
	for _, s := range types.Scripts {
		note(string(s.Name), s.Fields)
	}
	assert.Equal(t, map[string]api.RefType{"sheets.Image": "image", "stock.One": "template", "stock.Many[]": "template", "Filer.One": "template", "Filer.Many[]": "template", "Filer.Noise": "sound", "Filer.Level": "scene", "Digger.Hole": "template", "tagged.Picture": "image", "tagged.Shot": "template", "tagged.Shots[]": "template", "Tagged.Noise": "sound", "Tagged.Hums[]": "sound", "Tagged.Bell": "sound"}, got)
}
