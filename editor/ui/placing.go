package ui

import (
	"errors"
	"fmt"
	"math"
	"path"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// cardDrag is the type of a drag with a fileCard.
const cardDrag = "file-card"

// farthestDrop is how far from the middle of the view something can land, as times the
// distance of the eye. Close to the horizon, a pixel is hundreds of metres.
const farthestDrop = 10

// takeDrops lets cards of a browser be dropped on the scene.
func (p *scenePanel) takeDrops(scene *fluidui.Widget) {
	scene.DropTypes = []string{cardDrag}
	scene.CanDrop = func(fluidui.DragEvent) bool { return p.m.running.Get() && p.m.sceneInMiddle.Get() && p.shown.scale > 0 }
	scene.OnEvent = func(event fluidui.Event) {
		drag, _ := event.Value.(fluidui.DragEvent)
		card, ok := drag.Data.(fileCard)
		if event.Type != fluidui.Drop || !ok {
			return
		}
		ui := p.m.ui.Load()
		if bounds, some := ui.Bounds(sceneID); some {
			p.drop(card, p.shown.toScreen(drag.X-bounds.X, drag.Y-bounds.Y))
		}
	}
}

// drop adds what a card shows to the scene, at a point on the game's screen.
func (p *scenePanel) drop(card fileCard, at api.Vec2) {
	seen, ok := p.seen()
	if !ok {
		return
	}
	what, needs3D, err := p.m.thingOf(card)
	if err == nil && needs3D && seen.World == nil {
		err = fmt.Errorf("%s is 3D, and this view is 2D. A new scene can be in 3D", card.name())
	}
	if err != nil {
		p.m.report(err)
		return
	}
	what.Place = p.spotAt(seen, at, needs3D || seen.Eye) // the session refuses a 2D template in the 3D world
	p.m.selectNew(p.m.session().Add(what))
}

// thingOf returns the entity that shows what is on a card, still without a place.
func (m *model) thingOf(card fileCard) (what session.New, needs3D bool, err error) {
	if card.folder != "" {
		return what, false, errors.New("a folder cannot be in a scene: drag a file from it")
	}
	component, field, v := "Sprite", "Image", any(card.asset.name)
	switch card.asset.kind {
	case assetKind{file: api.FileImage}:
	case sheetKind:
		field, v = "Sheet", api.SheetRef(card.asset.name)
	case assetKind{file: api.FileModel}:
		component, field, needs3D = "Model", "File", true
	case templateKind:
		what.Template = templateFile(card.asset.name)
		needs3D, err = m.session().TemplateIs3D(what.Template)
		return what, needs3D, err
	default:
		return what, false, fmt.Errorf("%s has nothing to see. Choose it in a component or a script", card.name())
	}
	stored, err := value.Of(v)
	if err != nil {
		return what, false, fmt.Errorf("show %s: %w", card.name(), err)
	}
	what.Name = strings.TrimSuffix(card.name(), path.Ext(card.name()))
	what.Components = []scene.ComponentData{{Type: component, Fields: []api.Field{{Name: field, Value: stored}}}}
	return what, needs3D, nil
}

// seen returns the newest picture, without its pixels. It is false if there is none.
func (p *scenePanel) seen() (seen protocol.Picture, ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.newest == nil {
		return seen, false
	}
	n := p.newest
	return protocol.Picture{Size: n.Size, Screen: n.Screen, Corner: n.Corner, Scale: n.Scale, Whole: n.Whole, Eye: n.Eye, Scene: n.Scene, World: n.World, Unit: n.Unit}, true
}

// spotAt returns the place in the scene that is seen at a point on the game's screen. In
// 3D it is on the ground, or below the middle of the view where there is no ground.
func (p *scenePanel) spotAt(seen protocol.Picture, at api.Vec2, in3D bool) session.Spot {
	if !in3D || seen.World == nil {
		return session.OnScreen{At: api.Vec2{X: math.Round(at.X), Y: math.Round(at.Y)}, View: seen.Scene, Step: p.m.snapping.in(false), Unit: seen.Unit}
	}
	_, place, ok := seen.World.On(scene.Ground(0), at)
	if seen.Eye {
		eye := p.here().eye()
		middle := eye.Middle
		middle.Y = 0
		if !ok || place.Sub(middle).Length() > farthestDrop*eye.Distance {
			place = middle
		}
	} else if !ok {
		place = api.Vec3{}
	}
	if step := p.m.snapping.in(true); step > 0 {
		place = api.Vec3{X: roundTo(place.X, step), Y: place.Y, Z: roundTo(place.Z, step)}
	}
	return session.InWorld{At: place}
}

// middleSpot returns the place in the middle of the view, for what is added without pointing.
// It is nil if nothing is seen.
func (p *scenePanel) middleSpot() session.Spot {
	seen, ok := p.seen()
	if !ok || p.shown.scale == 0 {
		return nil
	}
	b := p.shown.bounds
	return p.spotAt(seen, p.shown.toScreen(b.X+b.W/2, b.Y+b.H/2), seen.Eye)
}
