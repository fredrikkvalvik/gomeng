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
	dir := filepath.Join(filepath.Dir(s.path), "templates")
	require.NoError(s.t, os.MkdirAll(dir, 0o755))
	require.NoError(s.t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644))
}

func (s *studio) entity(id string) (found Entity) {
	for _, e := range s.viewer.view().Entities {
		if e.ID == id {
			found = e
		}
	}
	return found
}

func TestPlaceATemplate(t *testing.T) {
	s, p := running(t)
	s.writeTemplate("rock.toml", rock)
	id, err := s.Add(New{Template: stone, Place: OnScreen{At: api.Vec2{X: 30, Y: 20}, View: scene.Matrix{A: 2, D: 2, X: 10}}})
	require.NoError(t, err)
	change := (<-p.received).(protocol.Change)
	assert.Len(t, change.Edit.(scene.AddEntities).Entities, 2)
	assert.Equal(t, Entity{ID: id, Name: "Rock", Template: "rock"}, s.entity(id))
	assert.Equal(t, Entity{ID: id + ".f", Name: "Flag", Parent: id, Part: true}, s.entity(id+".f"))
	assert.Equal(t, api.Vec2{X: 10, Y: 10}, s.scene.Entity(id).Transform.Position)

	s.Select(id)
	require.NoError(t, s.Edit(scene.SetField{Entity: id, Component: scene.TransformIndex, Field: "Layer", Value: api.Value{Kind: api.KindInt, Int: 1}}))
	link := s.viewer.view().Link
	require.NotNil(t, link)
	assert.Equal(t, "rock", link.Template)
	assert.True(t, link.IsOwn(scene.TransformIndex, "Layer"))
	assert.False(t, link.IsOwn(scene.TransformIndex, "Scale"))
	require.NoError(t, s.Follow(id, scene.TransformIndex, "Layer"))
	assert.Equal(t, 5, s.scene.Entity(id).Transform.Layer)

	require.NoError(t, s.Edit(scene.Rename{Entity: id, Name: "Mine"}))
	require.NoError(t, s.Edit(scene.Rename{Entity: id + ".f", Name: "Mine too"}))
	require.NoError(t, s.FollowAll(id))
	assert.Equal(t, "Flag", s.entity(id+".f").Name)
	s.Undo()
	assert.Equal(t, "Mine", s.entity(id).Name, "all at once")
	assert.Equal(t, "Mine too", s.entity(id+".f").Name)

	require.NoError(t, s.Unlink(id+".f"))
	assert.Equal(t, Entity{ID: id, Name: "Mine"}, s.entity(id))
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
	id, err := s.Add(New{Template: "templates/box.toml", Place: InWorld{At: api.Vec3{X: 1, Z: 2}}})
	require.NoError(t, err)
	assert.Equal(t, api.Vec3{X: 1, Z: 2}, scene.ComponentsOf[scene.Transform3D](s.scene.Entity(id))[0].Position)
	assert.True(t, s.entity(id).Is3D)

	_, err = s.Add(New{Template: "templates/box.toml", Place: OnScreen{}})
	assert.ErrorContains(t, err, "box is 3D")
	_, err = s.Add(New{Template: stone, Place: InWorld{}})
	assert.ErrorContains(t, err, "rock is 2D")
	_, err = s.Add(New{Template: "templates/gone.toml"})
	assert.ErrorContains(t, err, "no template gone")
}

func TestATemplateCannotBePlacedInItself(t *testing.T) {
	s, _ := running(t)
	s.writeTemplate("rock.toml", rock)
	s.writeTemplate("pile.toml", strings.ReplaceAll(rock, "Rock", "Pile"))
	require.NoError(t, s.OpenScene("templates/pile.toml"))
	_, err := s.Add(New{Template: "templates/pile.toml"})
	assert.ErrorContains(t, err, "hold each other")
	id, err := s.Add(New{Template: stone})
	require.NoError(t, err)
	assert.Equal(t, "r", s.entity(id).Parent, "a template has one entity at the top")
	require.NoError(t, s.Save(false))
	require.NoError(t, s.OpenScene(stone))
	_, err = s.Add(New{Template: "templates/pile.toml"})
	assert.ErrorContains(t, err, "hold each other: rock, pile, rock")
}

// The scene follows a template that something else changes, and keeps what is not saved.
func TestFollowsAChangedTemplate(t *testing.T) {
	s, p := running(t)
	s.writeTemplate("rock.toml", rock)
	id, err := s.Add(New{Template: stone})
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
	assert.Equal(t, 6, s.scene.Entity(id).Transform.Layer)
	assert.Equal(t, "Mine", s.entity(id).Name)
	view := s.viewer.view()
	assert.True(t, view.Unsaved)
	assert.False(t, view.Playing)
	assert.False(t, view.CanUndo)
	assert.Equal(t, protocol.Play{}, <-p.received)
	assert.IsType(t, protocol.Load{}, <-p.received)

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
	assert.Equal(t, 9, s.scene.Entity(id).Transform.Layer)
	assert.False(t, s.viewer.view().Unsaved, "a scene that only follows has nothing to save")
}
