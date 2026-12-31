package physics2d

import (
	"cmp"
	"math"
	"runtime"
	"slices"
	"sync"
	"time"

	b2 "github.com/dhannyell/box2d-go"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// World is the physics of one game. Box2D calculates, and lives on from update to update.
// Components have what is where and how fast. In every update, the World hands to Box2D what
// scripts have changed in them, and writes back what it has moved.
type World struct {
	settings Settings
	gravity  float64
	space    b2.WorldId
	things   map[who]*thing
	order    []*thing               // the parents before what is on them
	parts    map[b2.ShapeId]*part   // by their shapes
	maps     []*part                // those of Tiles
	tops     map[b2.ShapeId]float64 // how high ledges are, see measure
	live     []contact              // the shapes that touch now
	changed  bool                   // live has changed
	meetings []meeting              // what follows from live for scripts
	before   []pair                 // the meetings before the last update
	resting  map[who]bool           // what stood on something when the game was saved
	update   int                    // how many there have been
	looked   int                    // the one in which something unknown was looked for, or -1
	round    int                    // of sync
}

// who is an entity in one run of its scene. When the scene starts over, its entities have the
// same references, but they are others.
type who struct {
	Ref script.EntityRef
	Run string
}

func whoIs(e script.Subject) who {
	return who{e.Ref(), script.Loaded[script.Running](e).Run(e.Ref())}
}

// thing is a body in Box2D: an entity with a Body, or a fixed one with only a Collider or Tiles.
type thing struct {
	id     who
	on     script.Entity
	body   *Body // the component, or nil if it is fixed
	kind   b2.BodyType
	is     Body // what Box2D has been told, or has told us
	handle b2.BodyId
	frame  frame
	at     script.Vec2 // the Position when we last looked at it or changed it
	turned float64     // the same for the Rotation
	by     script.Vec2 // how far something steered moves in this step
	going  script.Vec2 // its velocity in the world when the step begins
	bottom float64     // see measure
	parts  []*part
	round  int
	walked int    // the update of its last Walk
	ground *thing // that this ended on, or nil
}

// making guards the list of all worlds in Box2D, which has room for 128. The games in a program
// share it.
var making sync.Mutex

func newWorld(settings Settings) *World {
	w := &World{
		settings: settings, gravity: settings.Gravity, looked: -1,
		things: map[who]*thing{}, parts: map[b2.ShapeId]*part{},
	}
	def := b2.DefaultWorldDef()
	def.Gravity = w.vector(script.Vec2{Y: w.gravity})
	create := func() bool {
		making.Lock()
		defer making.Unlock()
		w.space = b2.CreateWorld(&def)
		return !w.space.IsNull()
	}
	for try := 0; !create(); try++ {
		if try == 100 {
			panic("physics2d: too many games run at once")
		}
		runtime.GC() // which ends the worlds of games that are over
		time.Sleep(time.Millisecond)
	}
	runtime.AddCleanup(w, func(space b2.WorldId) {
		making.Lock()
		defer making.Unlock()
		b2.DestroyWorld(space)
	}, w.space)
	return w
}

// These go between the units of the game and the meters of Box2D.

func q(v float64) b2.Q { return b2.QFromFloat64(v) }

func number(v b2.Q) float64 { return b2.QToFloat64(v) }

func (w *World) length(v float64) b2.Q { return q(v / w.settings.Meter) }

func (w *World) vector(v script.Vec2) b2.Vec2 {
	return b2.V2(v.X/w.settings.Meter, v.Y/w.settings.Meter)
}

func (w *World) place(v script.Vec2) b2.Pos { return b2.ToPos(w.vector(v)) }

func (w *World) units(v b2.Vec2) script.Vec2 {
	return script.Vec2{X: number(v.X) * w.settings.Meter, Y: number(v.Y) * w.settings.Meter}
}

func turn(degrees float64) b2.Rot { return b2.MakeRot(q(math.Remainder(degrees, 360) / 360)) }

func degrees(r b2.Rot) float64 {
	return script.Vec2{X: number(r.Cos), Y: number(r.Sin)}.Angle()
}

// pose is where Box2D has the thing.
func (t *thing) pose(w *World) matrix {
	return rigid(w.units(b2.ToVec2(t.handle.GetPosition())), degrees(t.handle.GetRotation()))
}

func isNumber(v script.Vec2) bool {
	const most = 1e9
	return math.Abs(v.X) < most && math.Abs(v.Y) < most
}

func (w *World) setGravity(gravity float64) {
	if gravity == w.gravity {
		return
	}
	w.gravity = gravity
	w.space.SetGravity(w.vector(script.Vec2{Y: gravity}))
	for _, t := range w.order {
		if t.kind == b2.DynamicBody {
			t.handle.SetAwake(true)
		}
	}
}

// AfterScripts lets everything move.
func (w *World) AfterScripts(game script.Game, dt float64) {
	for e, body := range script.All[Body](game) {
		if !body.Steered {
			continue
		}
		if by := body.Velocity.Mul(dt); isNumber(by) && by != (script.Vec2{}) {
			e.SetPosition(e.Position().Add(by))
		}
		if by := sane(body.Spin) * dt; by != 0 {
			e.SetRotation(e.Rotation() + by)
		}
	}
	w.sync(game)
	for _, t := range w.order {
		if t.kind == b2.KinematicBody {
			w.plan(t)
		}
	}
	w.ride()
	for _, t := range w.order {
		w.steer(t, dt)
	}
	w.measure()
	w.step(dt)
	w.collect()
	w.writeBack()
	w.tell(game)
	w.update++
}

func (w *World) step(dt float64) {
	// It is only set while it is needed: Box2D would keep the whole game alive.
	w.space.SetPreSolveCallback(func(a, b b2.ShapeId, m *b2.Manifold) {
		if !w.stops(a, b, m.Normal) {
			m.PointCount = 0
		}
	}, func(a, b b2.ShapeId, _ b2.Pos, normal b2.Vec2) bool { return w.stops(a, b, normal) })
	defer w.space.SetPreSolveCallback(nil, nil)
	const parts = 4 // what Box2D advises
	w.space.Step(q(dt), parts)
}

// sync makes the things in Box2D those that the scene has now.
func (w *World) sync(game script.Game) {
	w.round++
	bodies := map[script.EntityRef]*Body{}
	for e, body := range script.All[Body](game) {
		bodies[e.Ref()] = body
	}
	in := frames{bodies, 5e4 * w.settings.Meter, map[script.EntityRef]frame{}}
	for e, body := range script.All[Body](game) {
		if at := in.of(e); at.there && bodies[e.Ref()] == body {
			w.thing(e, body, at)
		}
	}
	for e, c := range script.All[Collider](game) {
		if at := in.of(e); at.there {
			w.addPart(e, at, form{collider: *c})
		}
	}
	w.maps = w.maps[:0]
	for e, tiles := range script.All[Tiles](game) {
		if m, ok := e.Map(); ok {
			if at := in.of(e); at.there {
				p := w.addPart(e, at, form{isMap: true, tiles: *tiles, version: m.Version()})
				p.tiles = m
				w.maps = append(w.maps, p)
			}
		}
	}
	w.order = slices.DeleteFunc(w.order, func(t *thing) bool {
		t.parts = slices.DeleteFunc(t.parts, func(p *part) bool {
			gone := t.round != w.round || p.round != w.round
			if gone {
				w.dropShapes(p)
			}
			return gone
		})
		if t.round == w.round {
			return false
		}
		b2.DestroyBody(t.handle)
		delete(w.things, t.id)
		return true
	})
	slices.SortStableFunc(w.order, func(a, b *thing) int { return cmp.Compare(a.frame.depth, b.frame.depth) })
	for _, t := range w.order {
		w.makeShapes(t)
	}
}

// thing makes or updates the body of an entity. body is nil if it is fixed.
func (w *World) thing(e script.Entity, body *Body, at frame) *thing {
	kind := b2.StaticBody
	if body != nil {
		if kind = b2.DynamicBody; body.Steered {
			kind = b2.KinematicBody
		}
	}
	id := who{e.Ref(), at.run}
	t := w.things[id]
	if t == nil {
		def := b2.DefaultBodyDef()
		def.Type, def.Position, def.Rotation = kind, w.place(at.own.at), turn(at.angle)
		t = &thing{id: id, kind: kind, handle: b2.CreateBody(w.space, &def), frame: at, at: at.at, turned: e.Rotation(), walked: -2}
		t.is.Velocity.X = math.NaN() // so that everything is new
		w.things[t.id] = t
		w.order = append(w.order, t)
	}
	t.on, t.body, t.round = e, body, w.round
	if kind != t.kind {
		t.kind = kind
		t.handle.SetType(kind)
		t.is.Velocity.X = math.NaN()
		for _, p := range t.parts {
			w.dropShapes(p)
		}
	}
	switch kind {
	case b2.StaticBody:
		if at.own.at != t.frame.own.at || at.angle != t.frame.angle {
			w.jump(t, at)
		}
	case b2.DynamicBody:
		if at.at != t.at || e.Rotation() != t.turned { // a script did that
			w.jump(t, at)
		}
	}
	t.frame, t.at, t.turned = at, at.at, e.Rotation()
	if kind == b2.DynamicBody && *body != t.is {
		w.set(t, *body)
	}
	return t
}

// jump puts something in another place, without touching what is on the way.
func (w *World) jump(t *thing, to frame) {
	t.handle.WakeTouching()
	t.handle.SetTransform(w.place(to.own.at), turn(to.angle))
	t.handle.SetAwake(true)
}

// set tells Box2D what is new in the Body of something free.
func (w *World) set(t *thing, is Body) {
	if v := t.frame.parent.turn(is.Velocity); is.Velocity != t.is.Velocity && isNumber(v) {
		t.handle.SetLinearVelocity(w.vector(v))
	}
	if is.Spin != t.is.Spin {
		t.handle.SetAngularVelocity(q(sane(is.Spin) / 360))
	}
	t.handle.SetMotionLocks(b2.MotionLocks{AngularZ: is.Upright})
	t.handle.SetGravityScale(q(sane(is.Gravity)))
	t.handle.SetLinearDamping(q(max(sane(is.Drag), 0)))
	t.handle.SetAngularDamping(q(max(sane(is.Drag), 0)))
	if is.Weight != t.is.Weight {
		t.weigh(is.Weight)
	}
	t.is = is
	t.handle.SetAwake(true)
}

// weigh sets the weight, and how hard the thing is to turn. That goes by its shapes.
func (t *thing) weigh(weight float64) {
	if !(sane(weight) > 0) {
		return
	}
	t.handle.UpdateMassFromShapes()
	mass := t.handle.GetMassData()
	if was := number(mass.Mass); was > 0 {
		mass.RotationalInertia = q(number(mass.RotationalInertia) * weight / was)
	} else {
		mass.RotationalInertia = q(weight / 6) // as if it was a box of a meter
	}
	mass.Mass = q(weight)
	t.handle.SetMassData(mass)
}

// plan finds out how far something steered goes in this step: to where scripts have put it.
// More than a meter is a jump.
func (w *World) plan(t *thing) {
	t.by = t.frame.own.at.Sub(w.units(b2.ToVec2(t.handle.GetPosition())))
	around := script.ShortestTurn(degrees(t.handle.GetRotation()), t.frame.angle)
	if t.by.Length() > w.settings.Meter || math.Abs(around) > 90 {
		w.jump(t, t.frame)
		t.by = script.Vec2{}
	}
	if t.by.Length() < 1e-5*w.settings.Meter {
		t.by = script.Vec2{} // that is only from calculating
	}
}

// steer lets something steered travel, so that it pushes what is on the way.
func (w *World) steer(t *thing, dt float64) {
	switch t.kind {
	case b2.DynamicBody:
		t.going = w.units(t.handle.GetLinearVelocity())
	case b2.KinematicBody:
		t.going = t.by.Mul(1 / dt)
		around := script.ShortestTurn(degrees(t.handle.GetRotation()), t.frame.angle)
		if math.Abs(around) < 1e-3 {
			around = 0
		}
		t.handle.SetLinearVelocity(w.vector(t.going))
		t.handle.SetAngularVelocity(q(around / 360 / dt))
	}
}

// writeBack gives the entities of free bodies their places and speeds.
func (w *World) writeBack() {
	in := w.now()
	for _, t := range w.order {
		if t.kind != b2.DynamicBody {
			continue
		}
		parent := world
		if above, ok := t.on.Parent(); ok {
			parent = in.of(above).own // which may have just moved
		} else if !t.handle.IsAwake() && t.is == *t.body {
			continue
		}
		back, ok := parent.back()
		if !ok {
			continue
		}
		pose := t.pose(w)
		t.at = back.apply(pose.at)
		t.on.SetPosition(t.at)
		if turned := back.turn(pose.x).Angle(); !t.is.Upright && math.Abs(script.ShortestTurn(turned, t.turned)) > 1e-4 {
			t.on.SetRotation(turned)
			t.turned = turned
		}
		t.body.Velocity = back.turn(w.units(t.handle.GetLinearVelocity()))
		t.body.Spin = number(t.handle.GetAngularVelocity()) * 360
		t.is = *t.body
	}
}

// find returns the thing that something is, or nil. It may be new in this update.
func (w *World) find(on script.Subject) *thing {
	id := whoIs(on)
	if t := w.things[id]; t != nil || w.looked == w.update {
		return t
	}
	w.looked = w.update
	w.sync(on.Game())
	return w.things[id]
}

// state is what goes on after a reload. The rest is in components.
type state struct {
	Setting  float64 // the Gravity of the Settings; if that has changed, it counts
	Gravity  float64 // from SetGravity
	Meetings []pair  // so that nobody hears again of what touches already
	Resting  []who   // so that OnGround is right from the start
}

// SaveState leaves out what the last update has told: scripts have not heard it yet, and will
// not if the game goes on from here.
func (w *World) SaveState() ([]byte, error) {
	s := state{Setting: w.settings.Gravity, Gravity: w.gravity, Meetings: w.before}
	for _, t := range w.order {
		if w.rests(t) {
			s.Resting = append(s.Resting, t.id)
		}
	}
	return script.Encode(s)
}

// LoadState goes on from what SaveState returned.
func (w *World) LoadState(data []byte) error {
	var s state
	if err := script.Decode(data, &s); err != nil {
		return err
	}
	if s.Setting == w.settings.Gravity && isNumber(script.Vec2{X: s.Gravity}) {
		w.setGravity(s.Gravity)
	}
	w.meetings, w.resting = nil, map[who]bool{}
	for _, m := range s.Meetings {
		w.meetings = append(w.meetings, meeting{pair: m})
	}
	for _, id := range s.Resting {
		w.resting[id] = true
	}
	return nil
}
