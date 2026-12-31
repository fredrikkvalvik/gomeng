package particles

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// most is how many particles a game can have at once. More are too much to draw.
const most = 5000

// Swarm is the system. It has all particles of a game, and moves them.
type Swarm struct {
	playing  []*playing                    // in the order they began
	emitters map[script.EntityRef]*playing // what each Emitter plays now
	previews map[script.EntityRef]*playing // what each preview plays now
	effects  map[EffectRef]*prepared       // those that were needed in this update
	logged   map[string]bool               // the problems that the log has
	flat     []script.Picture              // of the last time, to use its memory again
	in3D     []script.Picture3D
	count    int // of all particles
}

func newSwarm() *Swarm {
	return &Swarm{emitters: map[script.EntityRef]*playing{}, previews: map[script.EntityRef]*playing{},
		effects: map[EffectRef]*prepared{}, logged: map[string]bool{}}
}

// playing is an effect that plays.
type playing struct {
	effect EffectRef
	in3D   bool
	once   bool   // it is from Play, so parts without an end are left out
	run    string // that of the scene it ends with
	global bool   // that is the global one
	always bool   // it goes on in a pause

	place *place  // where new ones begin
	age   float64 // seconds
	ended bool    // nothing new comes
	parts []bunch // by the parts of the effect
}

// bunch has the particles of one Part.
type bunch struct {
	particles []particle
	begun     bool          // the burst has been: of a part that is added later, it comes then
	due       float64       // how many should have come already, from 0 to 1
	look      script.Sprite // what they show
}

// particle is one of them. Its numbers from 0 to 1 are how much it has of what the Part says, so
// that a change of the Part counts for it too.
type particle struct {
	place     *place // where it began
	at, speed script.Vec3
	age       float64 // seconds
	life      float64 // from 0 to 1
	size      float64 // from 0 to 1
	spin      float64 // from 0 to 1
	angle     float64 // degrees
	sprite    script.Sprite
}

// prepared is an effect as it is in the data now.
type prepared struct {
	Effect
	there bool
	parts []preparedPart
}

type preparedPart struct {
	*Part
	from, to  script.Color
	animation script.Animation
	animated  bool
}

// play plays an effect once.
func (s *Swarm) play(on script.Entity, effect EffectRef, at place) {
	if !effect.IsSet() {
		return
	}
	p := s.start(on, effect, at)
	if p == nil {
		return
	}
	p.once = true
	for _, part := range s.prepare(effect).parts {
		if part.endless() {
			s.logOnce("part of an effect left out", effect, fmt.Errorf("%q has a Rate but no Time, so it would never end: only an Emitter can have it", part.Name))
		}
	}
}

// start makes an effect begin, or returns nil if it cannot.
func (s *Swarm) start(on script.Entity, effect EffectRef, at place) *playing {
	e := s.prepare(effect)
	switch {
	case !e.there:
		s.logOnce("effect not played", effect, errors.New("there is no such effect"))
		return nil
	case e.In3D && !at.in3D:
		s.logOnce("effect not played", effect, errors.New("it is for the 3D world, and what plays it is 2D"))
		return nil
	case !e.In3D && at.in3D:
		s.logOnce("effect not played", effect, errors.New("it is 2D, and what plays it is in the 3D world: turn In3D on"))
		return nil
	case !at.ok:
		return nil // it is flat, so nothing on it can be seen
	}
	running := script.Loaded[script.Running](on)
	p := &playing{effect: effect, in3D: e.In3D, place: &at,
		run: running.Run(on.Ref()), global: running.IsGlobal(on.Ref()), always: withParents(on, has[script.Realtime])}
	s.playing = append(s.playing, p)
	return p
}

// show plays an effect again and again in the middle of a preview.
func (s *Swarm) show(on script.EntityRef, effect EffectRef) {
	if p := s.previews[on]; p == nil || p.effect != effect {
		s.previews[on] = &playing{effect: effect}
	}
}

// AfterUpdate lets dt seconds of the player's time pass for all particles.
func (s *Swarm) AfterUpdate(game script.Game, dt float64) {
	clear(s.effects) // they can have changed
	s.followEmitters(game)
	s.followPreviews(game)
	running := script.Loaded[script.Running](game)
	speed := running.Speed(script.EntityRef{})
	s.playing = slices.DeleteFunc(s.playing, func(p *playing) bool {
		if !p.global && p.run != running.Run(script.EntityRef{}) {
			s.drop(p)
			return true
		}
		passed := dt
		if !p.always {
			passed *= speed
		}
		return !s.pass(p, passed)
	})
}

// followEmitters starts and ends what the Emitters play.
func (s *Swarm) followEmitters(game script.Game) {
	for ref, p := range s.emitters {
		if on, there := game.Entity(ref); !there || !has[Emitter](on) {
			p.ended = true
			delete(s.emitters, ref)
		}
	}
	for on, emitter := range script.All[Emitter](game) {
		ref := on.Ref()
		p := s.emitters[ref]
		if p != nil && (p.effect != emitter.Effect || p.run != script.Loaded[script.Running](game).Run(ref) || p.in3D != s.prepare(p.effect).In3D) {
			p.ended = true
			delete(s.emitters, ref)
			p = nil
		}
		hidden := withParents(on, script.Entity.Hidden)
		if hidden || !emitter.Effect.IsSet() {
			if p != nil {
				p.ended = true
				delete(s.emitters, ref)
			}
			continue
		}
		at := placeOf(on)
		if p != nil {
			if at.ok && at != *p.place {
				p.place = &at
			}
			continue
		}
		if p = s.start(on, emitter.Effect, at); p != nil {
			s.emitters[ref] = p
		}
	}
}

// rest is how many seconds a preview waits before the effect plays again, and lasting how long
// it plays a part that would never end.
const rest, lasting = 0.5, 2

// followPreviews starts what is shown in a preview again when it is over.
func (s *Swarm) followPreviews(game script.Game) {
	for ref, p := range s.previews {
		e := s.prepare(p.effect)
		if !e.there {
			continue
		}
		if p.place == nil || p.in3D != e.In3D {
			s.drop(p)
			running := script.Loaded[script.Running](game)
			p.place = &place{ok: true, in3D: e.In3D, axes: [3]script.Vec3{{X: 1}, {Y: 1}, {Z: 1}}}
			p.in3D, p.run, p.global = e.In3D, running.Run(ref), running.IsGlobal(ref)
			p.age = 0
			if !slices.Contains(s.playing, p) {
				s.playing = append(s.playing, p)
			}
		}
		if p.age > e.seconds()+rest {
			p.age = 0
			for i := range p.parts {
				p.parts[i].begun = false
			}
		}
	}
}

// drop takes away what an effect has made.
func (s *Swarm) drop(p *playing) {
	for _, b := range p.parts {
		s.count -= len(b.particles)
	}
	p.parts = nil
}

// prepare returns an effect as it is now.
func (s *Swarm) prepare(ref EffectRef) *prepared {
	if e, known := s.effects[ref]; known {
		return e
	}
	e := &prepared{}
	s.effects[ref] = e
	e.Effect, e.there = ref.Get()
	for i := range e.Parts {
		p := preparedPart{Part: &e.Parts[i], from: script.White()}
		if p.Color != "" {
			p.from = s.color(ref, p.Color)
		}
		p.to = p.from
		if p.EndColor != "" {
			p.to = s.color(ref, p.EndColor)
		}
		if p.Look.Animation.IsSet() {
			if sheet, ok := script.SheetOf(p.Look.Shown()); ok {
				p.animation, p.animated = sheet.Animation(p.Look.Animation)
			}
		}
		p.Vary = script.Clamp(p.Vary, 0, 1)
		e.parts = append(e.parts, p)
	}
	return e
}

func (s *Swarm) color(ref EffectRef, text string) script.Color {
	c, err := script.ParseColor(text)
	if err != nil {
		s.logOnce("color of an effect not used", ref, err)
		return script.White()
	}
	return c
}

func (s *Swarm) logOnce(what string, effect EffectRef, err error) {
	if key := fmt.Sprint(what, effect, err); !s.logged[key] {
		s.logged[key] = true
		slog.Error(what, "effect", effect.String(), "error", err)
	}
}

// pass moves an effect on by dt seconds. It returns false when it is over.
func (s *Swarm) pass(p *playing, dt float64) bool {
	e := s.prepare(p.effect)
	if !e.there {
		s.drop(p)
		return !p.once && !p.ended
	}
	for len(p.parts) < len(e.parts) {
		p.parts = append(p.parts, bunch{look: e.parts[len(p.parts)].Look})
	}
	for _, b := range p.parts[len(e.parts):] {
		s.count -= len(b.particles)
	}
	p.parts = p.parts[:len(e.parts)]
	left := 0
	for i, part := range e.parts {
		b := &p.parts[i]
		s.count -= len(b.particles)
		b.pass(part, dt, p.in3D)
		s.count += len(b.particles)
		if !p.ended && !(p.once && part.endless()) && part.Life > 0 {
			s.emit(p, b, part, dt)
		}
		left += len(b.particles)
	}
	p.age += dt
	if p.once && p.age >= e.comingFor() {
		p.ended = true
	}
	return !p.ended || left > 0
}

// pass moves all particles of a Part on by dt seconds.
func (b *bunch) pass(part preparedPart, dt float64, in3D bool) {
	if b.look != part.Look {
		b.look = part.Look
		for i := range b.particles {
			b.particles[i].sprite = part.Look
		}
	}
	if dt == 0 {
		return
	}
	step := part.step(dt, in3D)
	b.particles = slices.DeleteFunc(b.particles, func(p particle) bool { return !(p.age+dt < p.life*part.Life) })
	for i := range b.particles {
		b.particles[i].pass(part, step, dt)
	}
}

// step is what an amount of time does to the way and the speed of a particle.
type step struct {
	keeps, goes  float64     // what is left of the speed, and how far it goes with it
	faster, fall script.Vec3 // what gravity adds to the speed, and to the way
}

func (part preparedPart) step(dt float64, in3D bool) step {
	pull := script.Vec3{Y: part.Gravity}
	if in3D {
		pull.Y = -part.Gravity
	}
	drag := part.Drag
	if !(drag > 1e-6) {
		return step{1, dt, pull.Mul(dt), pull.Mul(dt * dt / 2)}
	}
	goes := -math.Expm1(-drag*dt) / drag
	return step{math.Exp(-drag * dt), goes, pull.Mul(goes), pull.Mul((dt - goes) / drag)}
}

func (p *particle) pass(part preparedPart, s step, dt float64) {
	p.age += dt
	p.at = p.at.Add(p.speed.Mul(s.goes)).Add(s.fall)
	p.speed = p.speed.Mul(s.keeps).Add(s.faster)
	p.angle += part.Spin * p.spin * dt
	if part.animated {
		p.sprite.Advance(part.animation, dt)
	}
}

// emit makes the particles that come in the next dt seconds.
func (s *Swarm) emit(p *playing, b *bunch, part preparedPart, dt float64) {
	if !b.begun {
		b.begun, b.due = true, 0
		for range min(part.Burst, most-s.count) {
			b.particles = append(b.particles, part.fresh(p.place))
			s.count++
		}
	}
	until := math.Inf(1)
	if part.Time > 0 {
		until = part.Delay + part.Time
	}
	coming := min(p.age+dt, until) - max(p.age, part.Delay)
	if !(coming > 0) || !(part.Rate > 0) {
		return
	}
	b.due += coming * part.Rate
	whole := math.Floor(b.due)
	b.due -= whole
	for range int(min(whole, float64(most-s.count))) {
		one := part.fresh(p.place)
		// They come one after the other, so some have been there for a while already.
		passed := rand.Float64() * coming
		if !(passed < one.life*part.Life) {
			continue
		}
		one.pass(part, part.step(passed, p.in3D), passed)
		b.particles = append(b.particles, one)
		s.count++
	}
}

// fresh returns a new particle.
func (part preparedPart) fresh(at *place) particle {
	vary := func() float64 { return 1 - part.Vary*rand.Float64() }
	begin := script.Vec3{X: part.Area.X * (rand.Float64() - 0.5), Y: part.Area.Y * (rand.Float64() - 0.5), Z: part.Area.Z * (rand.Float64() - 0.5)}
	p := particle{
		place: at, at: at.turn(begin), speed: at.turn(part.direction(at.in3D)).Mul(part.Speed * vary()),
		life: vary(), size: vary(), spin: vary(), sprite: part.Look,
	}
	if part.Turned == TurnedAny {
		p.angle = 360 * rand.Float64()
	}
	return p
}

// direction returns one that a new particle can go in, with a length of 1.
func (part preparedPart) direction(in3D bool) script.Vec3 {
	way, spread := part.Way, script.Clamp(part.Spread, 0, 180)
	if !in3D {
		way.Z = 0
	}
	if way.Length() == 0 {
		way, spread = script.Vec3{X: 1}, 180
	}
	way = way.Unit()
	if !in3D {
		at := script.Vec2{X: way.X, Y: way.Y}.Rotated(spread * (2*rand.Float64() - 1))
		return script.Vec3{X: at.X, Y: at.Y}
	}
	// Any height on the cap of a ball is as likely as another.
	along := 1 - rand.Float64()*(1-math.Cos(spread*math.Pi/180))
	beside := way.Cross(script.Vec3{Y: 1})
	if beside.Length() < 0.1 {
		beside = way.Cross(script.Vec3{X: 1})
	}
	beside = beside.Unit()
	sin, cos := math.Sincos(2 * math.Pi * rand.Float64())
	off := beside.Mul(cos).Add(way.Cross(beside).Mul(sin))
	return way.Mul(along).Add(off.Mul(math.Sqrt(max(0, 1-along*along))))
}

// endless says if the part goes on for as long as its Emitter.
func (p *Part) endless() bool { return p.Rate > 0 && !(p.Time > 0) }

// comingFor returns how many seconds new particles come for, without the parts that never end.
func (e *Effect) comingFor() (seconds float64) {
	for i := range e.Parts {
		if p := &e.Parts[i]; p.Rate > 0 && p.Time > 0 {
			seconds = max(seconds, max(p.Delay, 0)+p.Time)
		}
	}
	return seconds
}

// seconds returns how long there is something to see, at most. A part that would never end
// counts for a while.
func (e *Effect) seconds() (seconds float64) {
	for i := range e.Parts {
		p := &e.Parts[i]
		coming := 0.
		if p.Rate > 0 {
			coming = max(p.Delay, 0) + p.Time
		}
		if p.endless() {
			coming += lasting
		}
		seconds = max(seconds, coming+p.Life)
	}
	return seconds
}

// Pictures returns the particles of the 2D effects.
func (s *Swarm) Pictures() []script.Picture {
	s.flat = s.flat[:0]
	s.each(false, func(e *prepared, part preparedPart, p *particle, size script.Vec2, tint script.Color) {
		one := script.Picture{
			Under: p.place.under, Position: script.Vec2{X: p.place.at.X, Y: p.place.at.Y}, Offset: script.Vec2{X: p.at.X, Y: p.at.Y},
			Rotation: p.angle, Size: size, Sprite: p.sprite, Tint: tint, Glow: part.Glow, Layer: p.place.layer + e.Layer,
		}
		if part.Turned == TurnedFlight {
			one.Rotation += script.Vec2{X: p.speed.X, Y: p.speed.Y}.Angle()
		}
		s.flat = append(s.flat, one)
	})
	return s.flat
}

// Pictures3D returns the particles of the 3D effects.
func (s *Swarm) Pictures3D() []script.Picture3D {
	s.in3D = s.in3D[:0]
	s.each(true, func(e *prepared, part preparedPart, p *particle, size script.Vec2, tint script.Color) {
		one := script.Picture3D{
			Under: p.place.under, Position: p.place.at.Add(p.at),
			Rotation: p.angle, Size: size, Sprite: p.sprite, Tint: tint, Glow: part.Glow, Layer: p.place.layer + e.Layer,
		}
		if part.Turned == TurnedFlight {
			one.Along = p.speed
		}
		s.in3D = append(s.in3D, one)
	})
	return s.in3D
}

// each calls do for every particle that can be seen in one of the two worlds.
func (s *Swarm) each(in3D bool, do func(e *prepared, part preparedPart, p *particle, size script.Vec2, tint script.Color)) {
	for _, playing := range s.playing {
		e := s.effects[playing.effect]
		if playing.in3D != in3D || e == nil {
			continue
		}
		for i := range min(len(playing.parts), len(e.parts)) {
			part, particles := e.parts[i], playing.parts[i].particles
			for j := range particles {
				p := &particles[j]
				lived := script.Clamp(p.age/(p.life*part.Life), 0, 1)
				size := p.size
				if len(part.Scale) > 0 {
					size *= part.Scale.At(lived)
				}
				if both := part.Size.Mul(size); both.X > 0 && both.Y > 0 { // none is that of the image
					do(e, part, p, both, part.from.Mix(part.to, lived))
				}
			}
		}
	}
}
