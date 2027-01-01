package protocol

import (
	"image"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// pipe returns two connected ends.
func pipe(t *testing.T) (a, b *Conn) {
	t.Helper()
	x, y := net.Pipe()
	t.Cleanup(func() { x.Close(); y.Close() })
	return NewConn(x), NewConn(y)
}

func TestEveryMessageArrives(t *testing.T) {
	number := api.Value{Kind: api.KindFloat, Float: 1.5}
	fields := []api.Field{
		{Name: "Off", Value: api.Value{Kind: api.KindBool}}, // gob leaves out zero values
		{Name: "List", Value: api.Value{Kind: api.KindList, List: []api.Value{number}}},
	}
	state := scene.State{
		Document: scene.Document{Format: 1},
		Scripts:  []scene.ScriptState{{Entity: "a", Snapshot: api.Snapshot{Script: "Mover", Fields: fields, State: []byte{1}}}},
	}
	game := scene.GameState{Editing: "scenes/main.toml", Current: state, Global: &scene.State{Made: []api.EntityID{"b"}, Strayed: true}}

	tables := []api.DataTable{{Name: "enemies", Entries: []api.DataEntry{{Key: "ogre", Fields: fields}, {Key: "bat"}}}}
	levels := api.Shape{Kind: api.KindList, Item: &api.Shape{Kind: api.KindStruct, Struct: 0}} // it holds itself
	types := api.Types{
		Data:    []api.DataType{{Name: "enemies", Struct: 0, Fresh: fields}},
		Scripts: []api.ScriptType{{Name: "Mover", Fields: []api.FieldShape{{Name: "Kind", Shape: api.Shape{Kind: api.KindString, Refers: api.RefKind{What: api.RefData, Table: "enemies"}}}}}},
		Structs: []api.StructShape{{Fields: []api.FieldShape{{Name: "Levels", Shape: levels}, {Name: "Mood", Shape: api.Shape{Kind: api.KindString, Choices: []string{"calm"}}}}}},
	}

	transform := scene.NewTransform()
	placement := Placement{Entity: "a", Look: transform.Matrix(), Parent: transform.Matrix(), Areas: []scene.Rect{{Max: api.Vec2{X: 1, Y: 2}}}}
	messages := []Message{
		Hello{Version: Version},
		EntityState{ID: "a", Transform: scene.NewTransform(), Components: []ComponentState{{Type: "Script", Script: "Mover", Fields: fields}}},
		Select{Entity: "a"},
		Select{},
		Ready{Problem: "no"},
		Refused{ID: 3, Reason: "no"},
		Scripts{},
		Scripts{Problem: "no", Names: []api.ScriptName{"Mover"}},
		Others{Scene: "scenes/battle.toml", Entities: []EntityName{{ID: "b", Name: "Enemy", Parent: "a"}}},
		Saved{State: game, Window: image.Pt(3, 4)},
		Begin{},
		Paused{},
		Picture{Size: image.Pt(2, 1), Screen: image.Pt(20, 10), Selected: &placement, Pixels: []byte{1, 2, 3, 4, 5, 6, 7, 8}},
		Picture{Size: image.Pt(1, 1), Pixels: []byte{0, 0, 0, 9}},
		Picked{ID: 3, Hit: &placement},
		Picked{ID: 4},
		Show{Space: image.Pt(3, 4)},
		Pick{ID: 3, At: api.Vec2{X: 1.5}},
		Begin{State: game, Window: &image.Point{X: 3}, Playing: true},
		Load{State: game},
		Begin{Data: tables},
		LoadData{Tables: tables},
		ChangeData{Edit: data.SetField{Table: "enemies", Key: "ogre", Field: "Speed", Value: number, At: 1}},
		ChangeData{Edit: data.SetField{Table: "enemies", Key: "ogre", Field: "Speed"}},
		ChangeData{Edit: data.Add{Table: "enemies", Entry: tables[0].Entries[0], At: 2}},
		ChangeData{Edit: data.Remove{Table: "enemies", Key: "ogre"}},
		ChangeData{Edit: data.Move{Table: "enemies", Key: "ogre", To: 1}},
		ChangeData{Edit: data.Rename{Table: "enemies", Key: "ogre", To: "troll"}},
		Types{Types: types},
		Save{},
		Change{ID: 3, Edit: scene.SetField{Entity: "a", Component: scene.TransformIndex, Field: "Rotation", Value: number}},
		Change{Edit: scene.Rename{Entity: "a", Name: "b"}},
		Change{Edit: scene.SetLinks{Links: []scene.Link{{Entity: "a"}, {Entity: "b", Placed: &scene.Placed{Template: api.RefTo[api.TemplateRef]("rock"), Top: "b", Part: "r", Own: []scene.OwnField{{Component: scene.TransformIndex, Field: "Scale"}}}}}}},
		Change{Edit: scene.AddEntities{Entities: []scene.EntityData{{ID: "a", Name: "A", Transform: transform}}, At: []int{0}}},
		Change{Edit: scene.RemoveEntity{Entity: "a"}},
		Change{Edit: scene.MoveEntity{Entity: "a", Parent: "b", At: []int{0, 2}, Transform: &transform}},
		Change{Edit: scene.AddComponent{Entity: "a", Index: 1, Component: scene.ComponentData{Type: "Sprite", Fields: fields}}},
		Change{Edit: scene.RemoveComponent{Entity: "a", Index: 1}},
		Play{Playing: true},
		Play{},
		StandStill{On: true},
	}
	from, to := pipe(t)
	go func() {
		for _, m := range messages {
			from.Send(m)
		}
	}()
	for _, want := range messages {
		got, err := to.Receive()
		require.NoError(t, err)
		assert.Equal(t, want, got)
	}
}

func TestPlacementIsOnTheScreen(t *testing.T) {
	s := scene.New()
	parent, child := s.Add("Parent"), s.Add("Child")
	parent.Transform.Position = api.Vec2{X: 100, Y: 10}
	child.Transform.Position = api.Vec2{X: 5}
	require.NoError(t, child.SetParent(parent))
	twice := scene.Matrix{A: 2, D: 2, X: -30} // a camera that has moved and zooms
	p := PlacementOf(child, twice, twice.Mul(child.World()), nil)
	assert.Equal(t, api.Vec2{X: 180, Y: 20}, p.Look.Apply(api.Vec2{}))
	moved, ok := scene.Moved(p.Transform.Position, api.Vec2{X: 8, Y: 4}, p.Parent)
	assert.True(t, ok)
	assert.Equal(t, api.Vec2{X: 9, Y: 2}, moved, "8 on the screen is 4 in the scene")
}

func TestReceiveHello(t *testing.T) {
	receive := func(first Message) error {
		from, to := pipe(t)
		go from.Send(first)
		return to.ReceiveHello()
	}
	assert.NoError(t, receive(Hello{Version: Version}))
	assert.ErrorContains(t, receive(Hello{Version: Version - 1}), "run this in the folder of the game: gomeng update")
	assert.ErrorContains(t, receive(Hello{Version: Version + 1}), "get a newer gomeng")
	assert.ErrorContains(t, receive(Play{}), "not Hello")
}

func TestReceiveFailsWhenTheOtherSideCloses(t *testing.T) {
	a, b := pipe(t)
	require.NoError(t, a.Close())
	_, err := b.Receive()
	assert.Error(t, err)
}

func TestSendRefusesABadPicture(t *testing.T) {
	a, _ := pipe(t)
	assert.Error(t, a.Send(Picture{Size: image.Pt(2, 2), Pixels: []byte{1, 2, 3, 4}}))
	assert.Error(t, a.Send(Picture{Size: image.Pt(MaxPictureSide+1, 1)}))
	assert.Error(t, a.Send(Picture{}))
}
