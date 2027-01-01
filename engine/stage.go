package engine

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// Stage is a game without a window that only goes on when it is told to. It is
// what the package gametest is made of; tests of a game use that.
type Stage struct {
	// Adjust changes the settings of the game from the next Restart on. It can be nil.
	Adjust func(*api.GameSettings)

	settings api.GameSettings
	scripts  *scripting.Manager
	g        *game
	last     Input
}

// Input is what the player does during one update.
type Input struct {
	Pointer api.Vec2 // on the game's screen, in pixels
	Down    bool     // the left mouse button; the same as MouseLeft in Keys
	Keys    []api.Key
	Scroll  api.Vec2 // how far the wheel is turned; Y grows downwards
}

// NewStage loads the settings and the scripts of the game in the working directory. Call
// Restart before anything else.
func NewStage(host *script.Host) (*Stage, error) {
	settings, err := data.LoadSettings(gameFiles())
	if err != nil {
		return nil, err
	}
	scripts, err := scripting.NewManager(paths.Here, gameFiles(), host)
	if err != nil {
		return nil, err
	}
	scripts.LogProblems()
	return &Stage{settings: settings, scripts: scripts}, nil
}

// Restart starts the game from its beginning, or from another scene if start is
// the name of one. It saves in the directory savesIn.
func (s *Stage) Restart(start string, savesIn paths.OnDisk) error {
	if s.g != nil {
		for _, w := range s.g.worlds() {
			s.g.end(w)
		}
	}
	g := newGameWith(s.settings, s.scripts, diskIn(savesIn))
	g.adjust = s.Adjust
	if err := g.open(cmp.Or(api.RefTo[api.SceneRef](start), s.settings.Start)); err != nil {
		return err
	}
	s.g, s.last = g, Input{Pointer: api.Vec2{X: -1, Y: -1}}
	return nil
}

// Step lets one update of dt seconds pass.
func (s *Stage) Step(dt float64, in Input) {
	if s.g.over {
		return
	}
	if slices.Contains(in.Keys, "MouseLeft") {
		in.Down = true
	} else if in.Down {
		in.Keys = append(slices.Clone(in.Keys), "MouseLeft")
	}
	screen := s.g.screen()
	inside := in.Pointer.X >= 0 && in.Pointer.Y >= 0 && in.Pointer.X < float64(screen.X) && in.Pointer.Y < float64(screen.Y)
	mouse := pointing{at: in.Pointer, outside: !inside, pressed: in.Down && !s.last.Down, down: in.Down}
	keys := typing{held: map[api.Key]bool{}, scrolled: in.Scroll}
	for _, key := range in.Keys {
		keys.held[key] = true
		if !s.g.keys[key] {
			keys.pressed = append(keys.pressed, key)
		}
	}
	s.g.play(dt, mouse, keys)
	s.last = in
}

// KeyFor returns the key for an input: the key itself, or the first one of an action. It is
// false if there is none.
func (s *Stage) KeyFor(input api.Key) (api.Key, bool) {
	if input.IsKey() {
		return input, true
	}
	if action := api.RefTo[api.ActionRef](string(input)); s.g.actions.Knows(action) {
		if keys := s.g.actions.Inputs(action); len(keys) > 0 {
			return keys[0], true
		}
	}
	return "", false
}

// Reload lets the game go on in a new copy of itself, as after a change to its
// scripts.
func (s *Stage) Reload() error {
	state, err := s.g.Save()
	if err != nil {
		return err
	}
	return s.g.Load(state)
}

// Speed is that of the game's time. It is 0 in a pause.
func (s *Stage) Speed() float64 { return s.g.speed }

// Sounds returns what can be heard now.
func (s *Stage) Sounds() (heard []api.Voice) {
	for _, v := range s.g.sounds.voices {
		if !v.Held {
			heard = append(heard, v.Voice)
		}
	}
	return heard
}

// Pictures returns what the systems let the player see, besides the entities.
func (s *Stage) Pictures() (all []api.Picture) {
	for _, p := range s.g.pictures.flat {
		all = append(all, p.Picture)
	}
	return all
}

// Pictures3D is Pictures for the 3D world.
func (s *Stage) Pictures3D() (all []api.Picture3D) {
	for _, p := range s.g.pictures.in3D {
		all = append(all, p.Picture3D)
	}
	return all
}

// Spawn adds what is in a template to the current scene, and returns the first
// entity of it.
func (s *Stage) Spawn(template string, at api.Vec2) (api.Entity, error) {
	id, err := s.g.spawn(api.NoEntity, api.RefTo[api.TemplateRef](template), at)
	return s.spawned(template, id, err)
}

// Spawn3D is Spawn for a template that is 3D.
func (s *Stage) Spawn3D(template string, place api.Vec3) (api.Entity, error) {
	id, err := s.g.spawn3D(api.NoEntity, api.RefTo[api.TemplateRef](template), place)
	return s.spawned(template, id, err)
}

func (s *Stage) spawned(template string, id api.EntityID, err error) (api.Entity, error) {
	if err != nil {
		return nil, err
	}
	s.g.spawnWished()
	if e := s.g.Entity(id); e != nil {
		return scriptEntity{e, s.g}, nil
	}
	return nil, fmt.Errorf("the template %s cannot be added to the scene", template)
}

// Over says whether a script has ended the game.
func (s *Stage) Over() bool { return s.g.over }

// Scene returns the name of the current scene.
func (s *Stage) Scene() string {
	return string(filekind.NameOf(s.g.current.file))
}

// Entities returns everything that is there, also what is hidden: first that of
// the current scene, then that of the global one.
func (s *Stage) Entities() []api.Entity {
	return s.g.all(func(*scene.Entity) bool { return true })
}

// Game returns the game as systems see it.
func (s *Stage) Game() api.Game { return systemGame{s.g} }

// Name returns what an entity is called in its file, or nothing if it is gone.
func (s *Stage) Name(id api.EntityID) string {
	if e := s.g.Entity(id); e != nil {
		return e.Name
	}
	return ""
}

// Child returns the first entity with a name that moves with another, or false if there is
// none.
func (s *Stage) Child(of api.EntityID, name string) (api.Entity, bool) {
	parent := s.g.Entity(of)
	return s.g.forScripts(s.g.find(func(e *scene.Entity) bool {
		return parent != nil && e != parent && e.Name == name && e.MovesWith(parent)
	}))
}

// Shown says if an entity is there and neither hidden nor in something hidden.
func (s *Stage) Shown(id api.EntityID) bool {
	e := s.g.Entity(id)
	return e != nil && !e.IsHidden()
}

// OnScreen returns where an entity is on the game's screen, in pixels. It is false if it is
// gone, or in the 3D world where the camera does not see it.
func (s *Stage) OnScreen(id api.EntityID) (at api.Vec2, ok bool) {
	e := s.g.Entity(id)
	if e == nil {
		return at, false
	}
	s.g.arrange()
	return s.g.onScreen(e)
}

// Covers returns the area on the game's screen that an entity covers, in pixels,
// without what moves with it.
func (s *Stage) Covers(id api.EntityID) (first, last api.Vec2, ok bool) {
	e := s.g.Entity(id)
	if e == nil {
		return first, last, false
	}
	area := s.g.covers(e)
	return area.Min, area.Max, true
}

// Selected returns the button that the keys are on, or false if there is none.
func (s *Stage) Selected() (api.Entity, bool) {
	e := s.g.Entity(s.g.selected())
	if e == nil {
		return nil, false
	}
	return scriptEntity{e, s.g}, true
}

// Field puts a field of a script on an entity, as it is now, in what target
// points to.
func (s *Stage) Field(id api.EntityID, field api.FieldName, target any) error {
	e := s.g.Entity(id)
	if e == nil {
		return fmt.Errorf("there is no entity %s", id)
	}
	for _, c := range e.Components {
		if _, ok := c.Data.(*scene.Script); !ok {
			continue
		}
		fields, err := s.g.ScriptFields(c)
		if err != nil {
			return err
		}
		for _, f := range fields {
			if f.Name == field {
				return value.Into(f.Value, target)
			}
		}
	}
	return fmt.Errorf("no script on %s has a field %s", e, field)
}

// SetField changes a field of a script on an entity.
func (s *Stage) SetField(id api.EntityID, field api.FieldName, to any) error {
	e := s.g.Entity(id)
	if e == nil {
		return fmt.Errorf("there is no entity %s", id)
	}
	v, err := value.Of(to)
	if err != nil {
		return err
	}
	for i, c := range e.Components {
		if _, ok := c.Data.(*scene.Script); !ok {
			continue
		}
		fields, err := s.g.ScriptFields(c)
		if err != nil {
			return err
		}
		for _, f := range fields {
			if f.Name == field {
				_, err := s.g.setScriptField(s.g.worldOf(id), scene.SetField{Entity: id, Component: i, Field: field, Value: v})
				return err
			}
		}
	}
	return fmt.Errorf("no script on %s has a field %s", e, field)
}

// Problem says what is wrong with the scripts now, or nothing.
func (s *Stage) Problem() string { return s.g.ScriptProblem() }

// pictureSpace is how large a Picture is at most, if the game is not larger.
var pictureSpace = image.Pt(1920, 1080)

// Picture draws the game's screen, enlarged as in a window. It needs a window, and the
// main thread: see window.Beside.
func (s *Stage) Picture() (*image.RGBA, error) {
	size := s.g.screen()
	if size.X <= 0 || size.Y <= 0 {
		return nil, errors.New("the game has no size")
	}
	if larger := fit(size, pictureSpace, true); larger.X > size.X {
		size = larger
	}
	target := graphics.NewTarget(size)
	defer target.Free()
	s.g.overlays.fresh = false
	s.g.render(target, image.Rectangle{Max: size})
	picture := image.NewRGBA(image.Rectangle{Max: size})
	target.Read(picture.Pix)
	for i := 3; i < len(picture.Pix); i += 4 {
		picture.Pix[i] = 255 // a window has nothing behind it either
	}
	return picture, nil
}

// Updates is how many updates a number of seconds takes.
func Updates(seconds float64) int { return int(math.Ceil(seconds*window.UpdatesPerSecond - 1e-9)) }
