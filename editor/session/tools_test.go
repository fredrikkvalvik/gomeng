package session

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// answerTool waits for a tool to be used, and lets the game answer. It returns the problem
// that the window gets.
func answerTool(t *testing.T, s *studio, p *player, at ToolPlace, call api.ToolCall, answer api.ToolAnswer) string {
	t.Helper()
	problems := make(chan string, 1)
	s.UseTool(at, call, func(_ []api.ToolControl, problem string) { problems <- problem })
	var asked protocol.UseTool
	for ok := false; !ok; { // edits from before can come first
		asked, ok = (<-p.received).(protocol.UseTool)
	}
	assert.Equal(t, call, asked.Call)
	require.NoError(t, p.conn.Send(protocol.ToolUsed{ID: asked.ID, Answer: answer}))
	return <-problems
}

func whole(n int64) api.Value { return api.Value{Kind: api.KindInt, Int: n} }

func TestAToolChangesDataInOneStep(t *testing.T) {
	s, p := running(t)
	s.writeData("towers.toml", towers)
	<-p.received
	require.NoError(t, p.conn.Send(protocol.Types{Types: api.Types{
		Data: []api.DataType{{Name: "towers", Fresh: []api.Field{{Name: "Damage", Value: whole(1)}, {Name: "Range", Value: whole(3)}}}},
		Structs: []api.StructShape{{Fields: []api.FieldShape{
			{Name: "Damage", Shape: api.Shape{Kind: api.KindInt}}, {Name: "Range", Shape: api.Shape{Kind: api.KindInt}},
		}}},
	}}))
	s.waitFor(t, "types", func(v View) bool { return len(v.Tables) == 1 && v.Tables[0].Types != nil })
	entries := func() []api.DataEntry { return s.viewer.view().Tables[0].Entries }
	before := entries()

	at := ToolPlace{Place: Place{Table: "towers", Key: "archer"}}
	call := api.ToolCall{Tool: "Tower/Copy", Act: api.ToolAct{Kind: api.ToolClick, ID: "Copy"}}
	made := api.ToolEntry{Table: "towers", DataEntry: api.DataEntry{Key: "twin", Fields: []api.Field{{Name: "Damage", Value: whole(7)}, {Name: "Range", Value: whole(3)}}}}
	problem := answerTool(t, s, p, at, call, api.ToolAnswer{Changed: []api.Field{{Name: "Damage", Value: whole(5)}}, Data: []api.ToolEntry{made}})
	require.Empty(t, problem)
	assert.Equal(t, []api.DataEntry{
		{Key: "archer", Fields: []api.Field{{Name: "Damage", Value: whole(5)}}},
		{Key: "twin", Fields: []api.Field{{Name: "Damage", Value: whole(7)}}}, // the range is what it starts with
	}, entries())

	where, ok := s.Undo()
	require.True(t, ok)
	assert.Equal(t, at.Place, where)
	assert.Equal(t, before, entries(), "it was one step")

	made.Fields[0].Value = api.Value{Kind: api.KindString, String: "much"}
	problem = answerTool(t, s, p, at, call, api.ToolAnswer{Changed: []api.Field{{Name: "Damage", Value: whole(6)}}, Data: []api.ToolEntry{made}})
	assert.Equal(t, "towers twin, Damage: it must be a whole number, not text", problem)
	assert.Equal(t, before, entries(), "nothing of it is done")
}

func TestAToolChangesAFieldOfAScript(t *testing.T) {
	s, p := running(t)
	at := ToolPlace{Place: Place{Entity: s.id}, Component: 0, Field: "Reach"}
	call := api.ToolCall{Fields: []api.Field{{Name: "Low", Value: whole(1)}, {Name: "High", Value: whole(4)}}, Act: api.ToolAct{Kind: api.ToolClick, ID: "Raise"}}
	require.Empty(t, answerTool(t, s, p, at, call, api.ToolAnswer{Changed: []api.Field{{Name: "High", Value: whole(9)}}}))
	change, ok := (<-p.received).(protocol.Change)
	require.True(t, ok)
	want := api.Value{Kind: api.KindStruct, Fields: []api.Field{{Name: "Low", Value: whole(1)}, {Name: "High", Value: whole(9)}}}
	assert.Equal(t, scene.SetField{Entity: s.id, Component: 0, Field: "Reach", Value: want}, change.Edit)
}
