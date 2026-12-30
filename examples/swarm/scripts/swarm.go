package scripts

import (
	"math"
	"math/rand"
	"slices"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
)

func init() {
	script.Register(func() script.Script { return &Swarm{Most: 300} })
}

// Swarm moves all enemies, and knows how they are. One script does it for all of
// them, because in dev builds that takes a third of the time of a script on
// each, and because they have to know about each other to keep apart.
type Swarm struct {
	Most int // how many enemies there can be at once
	Seed int // for random places, or 0 for others every time

	Dart   script.TemplateRef
	Number script.TemplateRef // how much a hit has hurt
	Poof   script.TemplateRef // what is seen of an enemy's death

	Spit   script.SoundRef // of darts
	Hit    script.SoundRef
	Beaten script.SoundRef

	state      swarmState
	grid       grid
	ground     ground
	kinds      map[string]*EnemyKind // all there are, by key
	widest     float64               // the largest Radius of all kinds
	nextNumber float64               // seconds until another number can appear
	nextPoof   float64               // and another poof
}

type swarmState struct {
	Foes []foe
	Dice random.Source
}

// foe is one enemy.
type foe struct {
	ID     string
	Kind   script.Ref[EnemyKind]
	At     script.Vec2
	Health float64 // none left means that it is dead, and forgotten in the next update
	Full   float64 // the health it began with
	Push   script.Vec2
	Age    float64 // seconds; it begins anywhere, so that not all do the same
	Rest   float64 // see Strike
	Flash  float64 // seconds that it is white
	Wait   float64 // seconds to the next dart
}

const (
	edge    = 1.5  // how far from the edge of the map enemies stay
	tooFar  = 15.6 // an enemy that is further from the hero comes back elsewhere
	flash   = 0.08
	outX    = 11.1 // just out of sight of the hero, to the sides
	outY    = 6.75 // and up and down
	apart   = 0.7  // how close small enemies get to each other
	slowing = 7    // how quickly a push ends
)

func (s *Swarm) ScriptName() string { return "Swarm" }

func (s *Swarm) Handlers() []script.Handler {
	return []script.Handler{script.On(s.Appear), script.On(s.Suffer), script.On(s.Aim), script.On(s.Flee)}
}

func (s *Swarm) Start(ctx script.Context) { s.state.Dice = diceOf(s.Seed, "swarm") }

// look reads the data again, which can change while the game is played. Asking for a
// kind once for each enemy would take too long.
func (s *Swarm) look() {
	s.kinds, s.widest = map[string]*EnemyKind{}, 0
	for _, key := range script.AllData[EnemyKind]() {
		k, _ := key.Get()
		s.kinds[string(key)] = &k
		s.widest = max(s.widest, k.Radius)
	}
}

// kind returns nil if there is none.
func (s *Swarm) kind(key script.Ref[EnemyKind]) *EnemyKind {
	if s.kinds == nil {
		s.look()
	}
	return s.kinds[string(key)]
}

func (s *Swarm) Update(ctx script.Context, dt float64) {
	s.look()
	hero, ok := ctx.Find("Hero")
	if !ok || !s.ground.look(ctx) {
		return
	}
	s.nextNumber, s.nextPoof = s.nextNumber-dt, s.nextPoof-dt
	s.bury()
	s.grid.sort(s.state.Foes, s.ground.width, s.ground.height)
	to, damage := hero.Position(), 0.
	for i := range s.state.Foes {
		f := &s.state.Foes[i]
		e, there := ctx.Entity(f.ID)
		k := s.kind(f.Kind)
		if !there || k == nil {
			f.Health = 0
			if there {
				ctx.Destroy(f.ID) // its kind has been deleted
			}
			continue
		}
		distance := s.move(f, k, to, dt)
		e.SetPosition(f.At)
		if f.Flash > 0 {
			if f.Flash -= dt; f.Flash <= 0 {
				whiten(e, false)
			}
		}
		f.Rest -= dt
		if distance < k.Radius+heroRadius {
			damage = max(damage, k.Damage)
		}
		if k.Darts > 0 {
			s.shoot(ctx, f, k, to, distance, dt)
		}
	}
	if damage > 0 {
		ctx.Send(hero.ID(), Hurt{Damage: damage})
	}
}

// bury forgets the dead. They stay in the list until then, because the grid
// counts on their places.
func (s *Swarm) bury() {
	left := s.state.Foes[:0]
	for i := range s.state.Foes {
		if s.state.Foes[i].Health > 0 {
			left = append(left, s.state.Foes[i])
		}
	}
	s.state.Foes = left
}

// move takes one enemy a step further, and returns how far from the hero it is.
func (s *Swarm) move(f *foe, k *EnemyKind, to script.Vec2, dt float64) float64 {
	x, y := to.X-f.At.X, to.Y-f.At.Y
	distance := math.Sqrt(x*x+y*y) + 0.0001
	if distance > tooFar {
		f.At = s.outside(to)
		return distance
	}
	x, y = x/distance, y/distance
	f.Age += dt
	speed := k.Speed
	if k.Range > 0 && distance < k.Range {
		speed = 0
		if distance < k.Range*0.6 {
			speed = -k.Speed / 2
		}
	}
	if k.Dash > 0 {
		switch now := math.Mod(f.Age, k.Dash); {
		case now > k.Dash-0.7:
			speed *= 3.6
		case now > k.Dash-1.3: // it gathers strength, so that the player sees it coming
			speed = 0
			f.At.X += math.Sin(f.Age*60) * 0.05
		}
	}
	side := 0.
	if k.Sway > 0 {
		side = math.Sin(f.Age*4) * k.Sway
	}
	crowd := s.grid.crowd(s.state.Foes, f)
	f.At.X += (x*speed - y*side + f.Push.X + crowd.X) * dt
	f.At.Y += (y*speed + x*side + f.Push.Y + crowd.Y) * dt
	f.Push.X -= f.Push.X * slowing * dt
	f.Push.Y -= f.Push.Y * slowing * dt
	f.At = s.ground.keep(f.At, k.Flies)
	return distance
}

func (s *Swarm) shoot(ctx script.Context, f *foe, k *EnemyKind, to script.Vec2, distance, dt float64) {
	if f.Wait -= dt; f.Wait > 0 || !k.Boss && distance > k.Range+1.9 {
		return
	}
	f.Wait = k.Pause
	aim := math.Atan2(to.Y-f.At.Y, to.X-f.At.X) - float64(k.Darts-1)/2*k.Spread*math.Pi/180
	for i := range k.Darts {
		angle := aim + float64(i)*k.Spread*math.Pi/180
		dart := ctx.Spawn(s.Dart, f.At)
		ctx.Send(dart, Flight{Speed: script.Vec2{X: math.Cos(angle) * 4.7, Y: math.Sin(angle) * 4.7}, Damage: k.DartHit})
	}
	ctx.Play(s.Spit)
}

// Appear makes new enemies, as many as there is room for.
func (s *Swarm) Appear(ctx script.Context, come Come) {
	hero, ok := ctx.Find("Hero")
	k := s.kind(come.Kind)
	if !ok || k == nil || !s.ground.look(ctx) {
		return
	}
	from := hero.Position()
	for i := range come.Count {
		if len(s.state.Foes) >= s.Most && !k.Boss {
			return
		}
		at := s.outside(from)
		if come.Around {
			angle := float64(i) / float64(come.Count) * 2 * math.Pi
			at = s.ground.keep(script.Vec2{X: from.X + math.Cos(angle)*(outX+0.6), Y: from.Y + math.Sin(angle)*(outY+2.5)}, true)
		}
		s.state.Foes = append(s.state.Foes, foe{
			ID: ctx.Spawn(k.Template, at), Kind: come.Kind, At: at,
			Health: k.Health * come.Tough, Full: k.Health * come.Tough,
			Age: s.state.Dice.Float() * 3, Wait: s.state.Dice.Float() * k.Pause,
		})
	}
	if k.Boss {
		ctx.Announce(BossHurt{Part: 1})
	}
}

// outside returns a random place that the player cannot see, but that is on the
// map. At least two sides always have one, because the map is much larger than
// the screen.
func (s *Swarm) outside(hero script.Vec2) script.Vec2 {
	for {
		along := s.state.Dice.Between(-1, 1)
		at := script.Vec2{X: hero.X + along*outX, Y: hero.Y - outY}
		switch s.state.Dice.Int(4) {
		case 0:
			at.Y = hero.Y + outY
		case 1:
			at = script.Vec2{X: hero.X - outX, Y: hero.Y + along*outY}
		case 2:
			at = script.Vec2{X: hero.X + outX, Y: hero.Y + along*outY}
		}
		if at.X > edge && at.Y > edge && at.X < s.ground.width-edge && at.Y < s.ground.height-edge {
			return at
		}
	}
}

// Suffer finds out whom a strike hits.
func (s *Swarm) Suffer(ctx script.Context, strike Strike) {
	var hit []string
	for _, i := range s.grid.near(strike.At, strike.Radius+s.widest) {
		f := &s.state.Foes[i]
		if f.Health <= 0 || strike.Rest > 0 && f.Rest > 0 {
			continue
		}
		k := s.kind(f.Kind)
		if k == nil {
			continue // it goes in the next update
		}
		x, y, reach := f.At.X-strike.At.X, f.At.Y-strike.At.Y, strike.Radius+k.Radius
		if x*x+y*y > reach*reach || slices.Contains(strike.Spared, f.ID) {
			continue
		}
		if strike.Rest > 0 {
			f.Rest = strike.Rest
		}
		s.hurt(ctx, f, k, strike)
		hit = append(hit, f.ID)
		if strike.Most > 0 && len(hit) == strike.Most {
			break
		}
	}
	if len(hit) > 0 && strike.By != "" {
		ctx.Send(strike.By, Landed{Enemies: hit})
	}
}

func (s *Swarm) hurt(ctx script.Context, f *foe, k *EnemyKind, strike Strike) {
	f.Health -= strike.Damage
	x, y := f.At.X-strike.At.X, f.At.Y-strike.At.Y
	if d := math.Hypot(x, y); d > 0 && k.Weight > 0 {
		f.Push = script.Vec2{X: x / d * strike.Push / k.Weight, Y: y / d * strike.Push / k.Weight}
	}
	if s.nextNumber <= 0 {
		// Not every hit gets a number, or a blast would bury the screen in them.
		s.nextNumber = 0.04
		number := ctx.Spawn(s.Number, script.Vec2{X: f.At.X, Y: f.At.Y - k.Radius - 0.25})
		ctx.Send(number, Written{Text: strconv.Itoa(int(strike.Damage + 0.5))})
	}
	if k.Boss {
		ctx.Announce(BossHurt{Part: max(f.Health/f.Full, 0)})
	}
	if f.Health <= 0 {
		s.die(ctx, f, k)
		return
	}
	// A little different each time, because there are so many.
	ctx.PlaySound(script.Sound{File: s.Hit, Volume: 1, Pitch: 0.85 + 0.3*rand.Float64()})
	f.Flash = flash
	if e, ok := ctx.Entity(f.ID); ok {
		whiten(e, true)
	}
}

func (s *Swarm) die(ctx script.Context, f *foe, k *EnemyKind) {
	ctx.Announce(Beaten{Kind: f.Kind, At: f.At, Worth: k.Worth, Heart: k.Heart})
	if k.Boss {
		ctx.Announce(BossBeaten{})
	}
	ctx.Destroy(f.ID)
	ctx.Play(s.Beaten)
	if s.nextPoof <= 0 || k.Boss {
		s.nextPoof = 0.02
		ctx.Spawn(s.Poof, f.At)
	}
}

// Flee removes all other enemies when the boss is beaten.
func (s *Swarm) Flee(ctx script.Context, beaten BossBeaten) {
	for i := range s.state.Foes {
		if f := &s.state.Foes[i]; f.Health > 0 {
			f.Health = 0
			ctx.Destroy(f.ID)
			ctx.Spawn(s.Poof, f.At)
		}
	}
}

// Aim answers where enemies are.
func (s *Swarm) Aim(ctx script.Context, asked AimAsked) {
	var places []script.Vec2
	var far []float64 // the squares of how far places are, the closest first
	for i := range s.state.Foes {
		f := &s.state.Foes[i]
		x, y := f.At.X-asked.From.X, f.At.Y-asked.From.Y
		d := x*x + y*y
		if f.Health <= 0 || d > asked.Reach*asked.Reach {
			continue
		}
		if asked.Random {
			d = s.state.Dice.Float()
		}
		at := len(far)
		for at > 0 && far[at-1] > d {
			at--
		}
		if at >= asked.Count {
			continue
		}
		far = append(far, 0)
		places = append(places, script.Vec2{})
		copy(far[at+1:], far[at:])
		copy(places[at+1:], places[at:])
		far[at], places[at] = d, f.At
		if len(far) > asked.Count {
			far, places = far[:asked.Count], places[:asked.Count]
		}
	}
	if len(places) > 0 {
		ctx.Send(asked.By, AimFound{Weapon: asked.Weapon, Places: places})
	}
}

func (s *Swarm) SaveState() ([]byte, error) { return script.Encode(s.state) }

func (s *Swarm) LoadState(data []byte) error { return script.Decode(data, &s.state) }
