package data

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestLacks(t *testing.T) {
	text := func(s string) api.Value { return api.Value{Kind: api.KindString, String: s} }
	refers := func(to api.RefKind) api.Shape { return api.Shape{Kind: api.KindString, Refers: to} }
	items := api.RefKind{What: api.RefData, Table: "items"}
	sound, list := refers(api.RefKind{What: api.RefSound}), refers(items)
	types := api.Types{
		Data: []api.DataType{{Name: "items", Struct: 1, Fresh: []api.Field{{Name: "Noise", Value: text("hum.wav")}}}},
		Structs: []api.StructShape{
			{Fields: []api.FieldShape{{Name: "Noise", Shape: sound}}},
			{Fields: []api.FieldShape{
				{Name: "Noise", Shape: sound},
				{Name: "Next", Shape: refers(items), Optional: true},
				{Name: "Leads", Shape: api.Shape{Kind: api.KindEntity, Refers: api.RefKind{What: api.RefEntity}}, Optional: true},
				{Name: "Inside", Shape: api.Shape{Kind: api.KindStruct}},
				{Name: "Parts", Shape: api.Shape{Kind: api.KindList, Item: &list}},
				{Name: "Spares", Shape: api.Shape{Kind: api.KindList, Item: &list}, Optional: true},
			}},
		},
	}
	of := func(key api.EntryKey, fields ...api.Field) api.DataEntry {
		return api.DataEntry{Key: key, Fields: fields}
	}
	in := func(name api.FieldName, v api.Value) api.Field { return api.Field{Name: name, Value: v} }
	inside := func(sound string) api.Field {
		return in("Inside", api.Value{Kind: api.KindStruct, Fields: []api.Field{in("Noise", text(sound))}})
	}
	some := func(keys ...string) (v api.Value) {
		v.Kind = api.KindList
		for _, key := range keys {
			v.List = append(v.List, text(key))
		}
		return v
	}
	tables := []api.DataTable{{Name: "items", Entries: []api.DataEntry{
		of("rope", inside("hum.wav")),
		of("lamp", in("Noise", text("")), inside("gone.wav"), in("Next", text("gone")), in("Leads", api.RefTo[api.EntityRef]("gone1").Value())),
		of("bag", inside(""), in("Parts", some("rope", "")), in("Spares", some("", "rope"))),
	}}}
	has := Has(tables, func(to Target) bool { return to.Name == "hum.wav" })

	var got []string
	for _, p := range LacksIn(types, tables, has) {
		got = append(got, p.String())
	}
	assert.Equal(t, []string{
		"items lamp, Noise: it is empty",
		"items lamp, Leads: the entity is not there",
		`items lamp, Inside, Noise: there is no sound "gone.wav"`,
		"items bag, Inside, Noise: it is empty",
		"items bag, Parts, item 2: it is empty",
	}, got, "Check has the entry that is gone")
}
