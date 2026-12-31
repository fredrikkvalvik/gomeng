package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const (
	rock  = "format = 1\n\n[[entity]]\nid = \"r\"\nname = \"Rock\"\nposition = [0.0, 0.0]\nlayer = 5\n\n[[entity]]\nid = \"f\"\nname = \"Flag\"\nparent = \"r\"\nposition = [0.0, -4.0]\n"
	box   = "format = 1\n\n[[entity]]\nid = \"b\"\nname = \"Box\"\n\n[[entity.component]]\ntype = \"Transform3D\"\nscale = [2, 2, 2]\n"
	stone = "templates/rock.toml"
)

func (s *studio) writeTemplate(name, text string) {
	s.t.Helper()
	dir := filepath.Join(s.dir, "templates")
	require.NoError(s.t, os.MkdirAll(dir, 0o755))
	require.NoError(s.t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644))
}

// entity returns what the view says of an entity.
func (s *studio) entity(id scene.EntityID) (found Entity) {
	for _, e := range s.viewer.view().Entities {
		if e.ID == string(id) {
			found = e
		}
	}
	return found
}

// inScene returns an entity as it is in the scene.
func (s *studio) inScene(id scene.EntityID) *scene.Entity { return s.Session.scene.Entity(string(id)) }

func templateNamed(name string) api.TemplateRef { return api.RefTo[api.TemplateRef](name) }

func TestPlaceATemplate(t *testing.T) {
	s, p := running(t)
	s.writeTemplate("rock.toml", rock)
	id, err := s.Add(New{Template: templateNamed("rock"), Place: OnScreen{At: api.Vec2{X: 30, Y: 20}, View: scene.Matrix{A: 2, D: 2, X: 10}}})
	require.NoError(t, err)
	change := (<-p.received).(protocol.Change)
	assert.Len(t, change.Edit.(scene.AddEntities).Entities, 2)
	assert.Equal(t, Entity{ID: string(id), Name: "Rock", Template: "rock"}, s.entity(id))
	assert.Equal(t, Entity{ID: string(id) + ".f", Name: "Flag", Parent: string(id), Part: true}, s.entity(id+".f"))
	assert.Equal(t, api.Vec2{X: 10, Y: 10}, s.inScene(id).Transform.Position)

	s.Select(string(id))
	require.NoError(t, s.Edit(scene.SetField{Entity: id, Component: scene.TransformIndex, Field: "Layer", Value: api.Value{Kind: api.KindInt, Int: 1}}))
	link := s.viewer.view().Link
	require.NotNil(t, link)
	assert.Equal(t, "rock", link.Template)
	assert.True(t, link.IsOwn(scene.TransformIndex, "Layer"))
	assert.False(t, link.IsOwn(scene.TransformIndex, "Scale"))
	require.NoError(t, s.Follow(id, scene.TransformIndex, "Layer"))
	assert.Equal(t, 5, s.inScene(id).Transform.Layer)

	require.NoError(t, s.Edit(scene.Rename{Entity: id, Name: "Mine"}))
	require.NoError(t, s.Edit(scene.Rename{Entity: id + ".f", Name: "Mine too"}))
	require.NoError(t, s.FollowAll(id))
	assert.Equal(t, "Flag", s.entity(id+".f").Name)
	s.Undo()
	assert.Equal(t, "Mine", s.entity(id).Name, "all at once")
	assert.Equal(t, "Mine too", s.entity(id+".f").Name)

	require.NoError(t, s.Unlink(id+".f"))
	assert.Equal(t, Entity{ID: string(id), Name: "Mine"}, s.entity(id))
	assert.Nil(t, s.viewer.view().Link)
	for range 6 {
		s.Undo()
	}
	assert.Empty(t, s.entity(id), "the first step placed it")
	assert.False(t, s.viewer.view().Unsaved)
}

func TestPlaceATemplateIn3D(t *testing.T) {
	s, _ := running(t)
	s.writeTemplate("rock.toml", rock)
	s.writeTemplate("box.toml", box)
	in3D, err := s.TemplateIs3D("templates/box.toml")
	require.NoError(t, err)
	assert.True(t, in3D)
	id, err := s.Add(New{Template: templateNamed("box"), Place: InWorld{At: api.Vec3{X: 1, Z: 2}}})
	require.NoError(t, err)
	assert.Equal(t, api.Vec3{X: 1, Z: 2}, scene.ComponentsOf[scene.Transform3D](s.inScene(id))[0].Position)
	assert.True(t, s.entity(id).Is3D)

	_, err = s.Add(New{Template: templateNamed("box"), Place: OnScreen{}})
	assert.ErrorContains(t, err, "box is 3D")
	_, err = s.Add(New{Template: templateNamed("rock"), Place: InWorld{}})
	assert.ErrorContains(t, err, "rock is 2D")
	_, err = s.Add(New{Template: templateNamed("gone")})
	assert.ErrorContains(t, err, "no template gone")
}

func TestATemplateCannotBePlacedInItself(t *testing.T) {
	s, _ := running(t)
	s.writeTemplate("rock.toml", rock)
	s.writeTemplate("pile.toml", strings.ReplaceAll(rock, "Rock", "Pile"))
	require.NoError(t, s.OpenScene("templates/pile.toml"))
	_, err := s.Add(New{Template: templateNamed("pile")})
	assert.ErrorContains(t, err, "hold each other")
	id, err := s.Add(New{Template: templateNamed("rock")})
	require.NoError(t, err)
	assert.Equal(t, "r", s.entity(id).Parent, "a template has one entity at the top")
	require.NoError(t, s.Save(false))
	require.NoError(t, s.OpenScene(stone))
	_, err = s.Add(New{Template: templateNamed("pile")})
	assert.ErrorContains(t, err, "hold each other: rock, pile, rock")
}

func TestMakeATemplate(t *testing.T) {
	s, p := running(t)
	s.writeTemplate("rock.toml", rock)
	parent, err := s.Add(New{Name: "Parent"})
	require.NoError(t, err)
	id, err := s.Add(New{Name: "Tower", Parent: parent, Place: OnScreen{At: api.Vec2{X: 7, Y: 8}, View: scene.NewTransform().Matrix()}})
	require.NoError(t, err)
	flag, err := s.Add(New{Name: "Flag", Parent: id})
	require.NoError(t, err)
	inside, err := s.Add(New{Template: templateNamed("rock"), Parent: id})
	require.NoError(t, err)
	last, err := s.Add(New{Name: "Last", Parent: parent})
	require.NoError(t, err)
	s.Select(string(id))
	before := s.viewer.view().Entities
	for range 6 { // five edits and the selection
		<-p.received
	}

	for _, name := range []string{"", "a/b"} {
		_, err := NewTemplateRef(name)
		assert.ErrorContains(t, err, "cannot be the name")
	}
	assert.ErrorContains(t, s.MakeTemplate(id, templateNamed("rock")), "there is a template rock already")
	assert.ErrorContains(t, s.MakeTemplate(inside, templateNamed("more")), "unlink it first")
	assert.ErrorContains(t, s.MakeTemplate(inside+".f", templateNamed("more")), "comes from the template")
	assert.NoFileExists(t, filepath.Join(s.dir, "templates", "more.toml"))

	require.NoError(t, s.MakeTemplate(id, templateNamed("tower")))
	together := s.change(p).Edit.(scene.Together).Edits
	require.Len(t, together, 2)
	assert.Equal(t, scene.RemoveEntity{Entity: id}, together[0])
	assert.IsType(t, scene.AddEntities{}, together[1])
	assert.Equal(t, Entity{ID: string(id), Name: "Tower", Parent: string(parent), Template: "tower"}, s.entity(id))
	assert.True(t, s.entity(id+"."+flag).Part)
	assert.True(t, s.entity(id+"."+inside+".f").Part)
	assert.Equal(t, api.Vec2{X: 7, Y: 8}, s.inScene(id).Transform.Position)
	view := s.viewer.view()
	assert.EqualValues(t, last, view.Entities[len(view.Entities)-1].ID, "it is where it was in the list")
	assert.Contains(t, view.Templates, "templates/tower.toml")
	require.NotNil(t, view.Link)
	assert.Empty(t, view.Link.Own)
	made, _, err := scene.EngineTypes().LoadTemplate(os.DirFS(s.dir), "templates/tower.toml")
	require.NoError(t, err)
	copied, _ := made.Copy("", api.Vec2{}, func() string { return scene.NewID() })
	assert.Len(t, copied, 4)

	s.Undo()
	assert.Equal(t, before, s.viewer.view().Entities)
	assert.FileExists(t, filepath.Join(s.dir, "templates", "tower.toml"))
	s.Redo()
	assert.Equal(t, "tower", s.entity(id).Template)

	require.NoError(t, s.Save(false))
	require.NoError(t, s.OpenScene("templates/tower.toml"))
	assert.ErrorContains(t, s.MakeTemplate(id, templateNamed("again")), "at the top of a template already")
}

func TestMakeATemplateIn3D(t *testing.T) {
	s, _ := running(t)
	id, err := s.Add(New{Name: "Box", Place: InWorld{At: api.Vec3{X: 1, Z: 2}}})
	require.NoError(t, err)
	require.NoError(t, s.MakeTemplate(id, templateNamed("box")))
	assert.Equal(t, api.Vec3{X: 1, Z: 2}, scene.ComponentsOf[scene.Transform3D](s.inScene(id))[0].Position)
	data, err := os.ReadFile(filepath.Join(s.dir, "templates", "box.toml"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "position = [0.0, 0.0, 0.0]")
}

// The scene follows a template that something else changes, and keeps what is not saved.
func TestFollowsAChangedTemplate(t *testing.T) {
	s, p := running(t)
	s.writeTemplate("rock.toml", rock)
	id, err := s.Add(New{Template: templateNamed("rock")})
	require.NoError(t, err)
	require.NoError(t, s.Edit(scene.Rename{Entity: id, Name: "Mine"}))
	s.SetPlaying(true)
	for range 3 {
		<-p.received
	}
	s.followScene()
	assert.Empty(t, p.received, "nothing has changed")

	s.writeTemplate("rock.toml", strings.ReplaceAll(rock, "layer = 5", "layer = 6"))
	s.followScene()
	assert.Equal(t, 6, s.inScene(id).Transform.Layer)
	assert.Equal(t, "Mine", s.entity(id).Name)
	view := s.viewer.view()
	assert.True(t, view.Unsaved)
	assert.False(t, view.Playing)
	assert.Equal(t, protocol.Play{}, <-p.received)
	assert.IsType(t, protocol.Load{}, <-p.received)

	// Undo only takes back what the user did, and not what has changed in the template.
	s.Undo()
	assert.Equal(t, "Rock", s.entity(id).Name)
	assert.Equal(t, 6, s.inScene(id).Transform.Layer)
	s.Redo()
	assert.Equal(t, "Mine", s.entity(id).Name)
	for range 4 {
		<-p.received
	}

	s.writeTemplate("rock.toml", "format = ")
	s.followScene()
	<-p.received
	<-p.received
	assert.True(t, s.entity(id).Broken)
	s.followScene()
	assert.Empty(t, p.received, "once is enough")
	s.writeTemplate("rock.toml", rock)
	s.followScene()
	assert.False(t, s.entity(id).Broken)
	assert.Equal(t, "Mine", s.entity(id).Name, "it was kept")

	require.NoError(t, s.Save(false))
	require.NoError(t, s.OpenScene(stone))
	require.NoError(t, s.Edit(scene.SetField{Entity: "r", Component: scene.TransformIndex, Field: "Layer", Value: api.Value{Kind: api.KindInt, Int: 9}}))
	require.NoError(t, s.Save(false))
	require.NoError(t, s.OpenScene("main.toml"))
	assert.Equal(t, 9, s.inScene(id).Transform.Layer)
	assert.False(t, s.viewer.view().Unsaved, "a scene that only follows has nothing to save")
}

// An edit names a component by its index, which means another one when the template has
// other components.
func TestUndoEndsWhereATemplateHasOtherComponents(t *testing.T) {
	s, _ := running(t)
	s.writeTemplate("rock.toml", rock)
	id, err := s.Add(New{Template: templateNamed("rock")})
	require.NoError(t, err)
	require.NoError(t, s.Edit(scene.Rename{Entity: id, Name: "Mine"}))
	require.NoError(t, s.OpenScene(stone))
	require.NoError(t, s.Edit(scene.AddComponent{Entity: "r", Component: scene.ComponentData{Type: "Sprite"}}))
	require.NoError(t, s.OpenScene("main.toml"))
	assert.Equal(t, "Mine", s.entity(id).Name)
	s.Undo()
	assert.Equal(t, stone, s.viewer.view().SceneFile, "the edits to the scene are gone from the history")
	assert.False(t, s.viewer.view().CanUndo)
}

func TestASceneShowsAnUnsavedTemplate(t *testing.T) {
	s, _ := running(t)
	s.writeTemplate("rock.toml", rock)
	id, err := s.Add(New{Template: templateNamed("rock")})
	require.NoError(t, err)
	require.NoError(t, s.OpenScene(stone))
	require.NoError(t, s.Edit(scene.SetField{Entity: "r", Component: scene.TransformIndex, Field: "Layer", Value: api.Value{Kind: api.KindInt, Int: 9}}))
	require.NoError(t, s.OpenScene("main.toml"))
	assert.Equal(t, 9, s.inScene(id).Transform.Layer)
	s.followScene()
	require.NoError(t, s.Save(false))
	s.followScene()
	assert.Equal(t, 9, s.inScene(id).Transform.Layer)
	assert.True(t, s.viewer.view().CanUndo)
}
