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
	s.UseTool(at, call, false, func(_ api.ToolAnswer, problem string) { problems <- problem })
	if at.Entity.IsSet() {
		call.Children = childrenOf(s.scene.Scene, at.Entity)
	}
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
	p.tell(t, api.Types{
		Data: []api.DataType{{Name: "towers", Fresh: []api.Field{{Name: "Damage", Value: whole(1)}, {Name: "Range", Value: whole(3)}}}},
		Structs: []api.StructShape{{Fields: []api.FieldShape{
			{Name: "Damage", Shape: api.Shape{Kind: api.KindInt}}, {Name: "Range", Shape: api.Shape{Kind: api.KindInt}},
		}}},
	})
	s.waitFor(t, "types", func(v View) bool { return s.table("towers").Types != nil })
	entries := func() []api.DataEntry { return s.table("towers").Entries }
	before := entries()

	at := ToolPlace{Table: "towers", Key: "archer"}
	call := api.ToolCall{Tool: "Tower/Copy", Act: api.ToolAct{Kind: api.ToolClick, ID: "Copy"}}
	made := api.ToolEntry{Table: "towers", Key: "twin", Fields: []api.Field{{Name: "Damage", Value: whole(7)}, {Name: "Range", Value: whole(3)}}}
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
	at := ToolPlace{Entity: s.id, Component: 0, Field: "Reach"}
	call := api.ToolCall{Fields: []api.Field{{Name: "Low", Value: whole(1)}, {Name: "High", Value: whole(4)}}, Act: api.ToolAct{Kind: api.ToolClick, ID: "Raise"}}
	require.Empty(t, answerTool(t, s, p, at, call, api.ToolAnswer{Changed: []api.Field{{Name: "High", Value: whole(9)}}}))
	change, ok := (<-p.received).(protocol.Change)
	require.True(t, ok)
	want := api.Value{Kind: api.KindStruct, Fields: []api.Field{{Name: "Low", Value: whole(1)}, {Name: "High", Value: whole(9)}}}
	assert.Equal(t, scene.SetField{Entity: s.id, Component: 0, Field: "Reach", Value: want}, change.Edit)
}

func TestAToolPlacesTemplatesInOneStep(t *testing.T) {
	s, p := running(t)
	s.writeTemplate("rock.toml", rock)
	names := func() (all []string) {
		for _, e := range s.viewer.view().Entities {
			all = append(all, e.Name)
		}
		return all
	}
	before := names()
	at := ToolPlace{Entity: s.id, Component: 0}
	call := api.ToolCall{Act: api.ToolAct{Kind: api.ToolStroke}}
	under := childrenOf(s.scene.Scene, s.id)
	require.Len(t, under, 1)
	child := under[0]

	stroke := api.ToolAnswer{
		Spawn:  []api.ToolChild{{Template: api.RefTo[api.TemplateRef]("rock"), Place: api.Vec3{X: 1.234}}, {Template: api.RefTo[api.TemplateRef]("rock"), Place: api.Vec3{X: 5}}},
		Move:   []api.ToolChild{{ID: child.ID, Place: api.Vec3{X: 8, Y: 9}}},
		Remove: nil,
	}
	require.Empty(t, answerTool(t, s, p, at, call, stroke))
	now := childrenOf(s.scene.Scene, s.id)
	require.Len(t, now, 3)
	assert.Equal(t, api.Vec3{X: 8, Y: 9}, now[0].Place)
	assert.Equal(t, api.Vec3{X: 1.23}, now[1].Place)
	assert.Equal(t, api.Vec3{X: 5}, now[2].Place, "they are in the order in which they were painted")
	assert.Equal(t, "rock", now[2].Template.String())

	_, ok := s.Undo()
	require.True(t, ok)
	assert.Equal(t, before, names(), "a stroke is one step")

	problem := answerTool(t, s, p, at, call, api.ToolAnswer{Spawn: stroke.Spawn, Remove: []api.EntityID{"gone"}})
	assert.Equal(t, `"gone" is not right under the entity of the tool`, problem)
	assert.Equal(t, before, names())

	require.Empty(t, answerTool(t, s, p, at, call, api.ToolAnswer{Remove: []api.EntityID{child.ID}}))
	assert.Empty(t, childrenOf(s.scene.Scene, s.id))
}

func TestAToolThatIsOnlyTriedChangesNothing(t *testing.T) {
	s, p := running(t)
	tried := make(chan api.ToolAnswer, 1)
	s.UseTool(ToolPlace{Entity: s.id}, api.ToolCall{}, true, func(a api.ToolAnswer, _ string) { tried <- a })
	asked := (<-p.received).(protocol.UseTool)
	answer := api.ToolAnswer{Changed: []api.Field{{Name: "Speed", Value: whole(9)}}}
	require.NoError(t, p.conn.Send(protocol.ToolUsed{ID: asked.ID, Answer: answer}))
	assert.Equal(t, answer, <-tried)
	_, ok := s.Undo()
	assert.False(t, ok)
}

func TestAToolIsAnsweredWhenTheGameEnds(t *testing.T) {
	s, p := running(t)
	problems := make(chan string, 1)
	s.UseTool(ToolPlace{Entity: s.id}, api.ToolCall{}, false, func(_ api.ToolAnswer, problem string) { problems <- problem })
	<-p.received
	require.NoError(t, p.conn.Close())
	assert.Equal(t, "The game has stopped.", <-problems)
}

func TestTouch(t *testing.T) {
	s, p := running(t)
	found := make(chan []api.Vec3, 1)
	s.Touch(s.id, []api.Vec2{{X: 1}}, func(places []api.Vec3) { found <- places })
	asked := (<-p.received).(protocol.Touch)
	assert.Equal(t, protocol.Touch{ID: asked.ID, Entity: s.id, At: []api.Vec2{{X: 1}}}, asked)
	require.NoError(t, p.conn.Send(protocol.Touched{ID: asked.ID, Places: []api.Vec3{{Y: 2}}}))
	assert.Equal(t, []api.Vec3{{Y: 2}}, <-found)

	s.TouchPreview([]api.Vec2{{X: 3}}, true, func(places []api.Vec3) { found <- places })
	inPreview := (<-p.received).(protocol.TouchPreview)
	assert.Equal(t, protocol.TouchPreview{ID: inPreview.ID, At: []api.Vec2{{X: 3}}, Through: true}, inPreview)
	s.Touch(s.id, nil, func([]api.Vec3) {})
	<-p.received
	require.NoError(t, p.conn.Send(protocol.Touched{ID: inPreview.ID, Places: []api.Vec3{{Z: 4}}}))
	assert.Equal(t, []api.Vec3{{Z: 4}}, <-found, "another question does not take its answer")

	s.Touch(s.id, nil, func(places []api.Vec3) { found <- places })
	<-p.received
	require.NoError(t, p.conn.Close())
	assert.Empty(t, <-found, "it waits for a game that has ended")
}
