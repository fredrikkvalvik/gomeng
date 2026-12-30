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
	got := map[string]string{}
	note := func(of string, fields []api.FieldShape) {
		for _, f := range fields {
			if f.Gizmo != "" {
				got[of+"."+f.Name] = f.Gizmo
			}
			if f.Shape.Kind == api.KindStruct {
				got[of+"."+f.Name+".Deep"] = types.Structs[f.Shape.Struct].Fields[0].Gizmo
			}
		}
	}
	for _, d := range types.Data {
		if d.Name == "tagged" {
			note("data", types.Structs[d.Struct].Fields)
		}
	}
	for _, s := range types.Scripts {
		if s.Name == "Tagged" {
			note("script", s.Fields)
		}
	}
	assert.Equal(t, map[string]string{
		"data.Range": "radius", "data.Reach": "box", "data.Inside.Deep": "radius",
		"script.Range": "radius", "script.Feet": "point",
	}, got)
	assert.ElementsMatch(t, []string{
		"tagged.Range: the gizmo radius of data is only seen in a preview, see RegisterPreview",
		"tagged.Reach: the gizmo box of data is only seen in a preview, see RegisterPreview",
		"tagged.Wrong: the gizmo radius is for a float64",
		`tagged.Typo: there is no gizmo "radios"`,
		"Tagged.Wrong: the gizmo radius is for a float64",
		"Tagged.Tune: a file needs no Ref: use SoundFile",
		"Tagged.Pals: it refers to Tagged, which is not registered as data",
		`movie: there is no kind of file "movie"`,
		"the workbench Sketch: its modes are only seen on a preview, see RegisterPreview",
	}, types.Problems)
}

func TestFilesByType(t *testing.T) {
	types, err := newHost(t).Types()
	require.NoError(t, err)
	got := map[string]string{}
	note := func(of string, fields []api.FieldShape) {
		for _, f := range fields {
			if f.Shape.File != "" {
				got[of+"."+f.Name] = f.Shape.File
			}
			if f.Shape.Item != nil && f.Shape.Item.File != "" {
				got[of+"."+f.Name+"[]"] = f.Shape.Item.File
			}
		}
	}
	for _, d := range types.Data {
		note(d.Name, types.Structs[d.Struct].Fields)
	}
	for _, s := range types.Scripts {
		note(s.Name, s.Fields)
	}
	assert.Equal(t, map[string]string{"sheets.Image": "image", "stock.One": "template", "stock.Many[]": "template", "stock.Own": "sound", "Filer.One": "template", "Filer.Many[]": "template", "tagged.Picture": "image", "tagged.Shot": "template", "tagged.Shots[]": "template", "tagged.Own": "sound", "Tagged.Noise": "sound"}, got)
}
