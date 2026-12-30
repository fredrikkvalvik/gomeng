package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Arsenal{} })
}

// Arsenal is on the hero, and fires all of its weapons by itself.
type Arsenal struct{ state arsenalState }

type arsenalState struct {
	Owned []owned
	Stats Stats
	Over  bool
}

// owned is a weapon that the hero has.
type owned struct {
	Weapon script.Ref[Weapon]
	Level  int
	Left   float64 // seconds until it fires
}

func (a *Arsenal) ScriptName() string { return "Arsenal" }

func (a *Arsenal) Handlers() []script.Handler {
	return []script.Handler{script.On(a.Learn), script.On(a.Improve), script.On(a.Fire), script.On(a.Stop)}
}

func (a *Arsenal) Update(ctx script.Context, dt float64) {
	if a.state.Over {
		return
	}
	for i := range a.state.Owned {
		o := &a.state.Owned[i]
		w, level, ok := o.now()
		if !ok || w.Does == circles {
			continue
		}
		if o.Left -= dt; o.Left > 0 {
			continue
		}
		o.Left = max(o.Left+level.Pause*(1-a.state.Stats.Haste), 0)
		if w.Does == bursts {
			a.burst(ctx, w, level)
			continue
		}
		ctx.Announce(AimAsked{
			By: ctx.ID(), Weapon: o.Weapon, From: ctx.Position(),
			Count: level.Count, Reach: level.Reach, Random: w.Does == strikes,
		})
	}
}

func (a *Arsenal) burst(ctx script.Context, w Weapon, level WeaponLevel) {
	ctx.Play(w.Sound)
	ctx.Announce(Strike{At: ctx.Position(), Radius: level.Reach, Damage: a.damage(level), Push: level.Push})
	ring := ctx.SpawnUnder(ctx.ID(), w.Template, script.Vec2{})
	ctx.Send(ring, Sized{Scale: level.Reach / 3}) // half of the image
}

// beside is the angle between bolts that fly at the same enemy, in degrees.
const beside = 10.3

// Fire uses a weapon on the enemies that have been found for it.
func (a *Arsenal) Fire(ctx script.Context, found AimFound) {
	w, level, ok := a.owns(found.Weapon)
	if !ok || a.state.Over {
		return
	}
	ctx.Play(w.Sound)
	if w.Does == strikes {
		for _, at := range found.Places {
			ctx.Announce(Strike{At: at, Radius: 0.875, Damage: a.damage(level), Push: level.Push})
			ctx.Spawn(w.Template, at.Sub(script.Vec2{Y: 1.875})) // the lower end hits
		}
		return
	}
	from := ctx.Position()
	for i := range level.Count {
		to := found.Places[i%len(found.Places)]
		angle := to.Sub(from).Angle()
		// More bolts than enemies fly next to each other.
		if again := i / len(found.Places); again%2 == 1 {
			angle += beside * float64(again/2+1)
		} else {
			angle -= beside * float64(again/2)
		}
		bolt := ctx.Spawn(w.Template, from)
		ctx.Send(bolt, Flight{
			Speed:  script.FromAngle(angle).Mul(11.9),
			Damage: a.damage(level), Push: level.Push, Pierce: level.Pierce,
		})
	}
}

// owns returns a weapon as the hero has it.
func (a *Arsenal) owns(key script.Ref[Weapon]) (Weapon, WeaponLevel, bool) {
	for _, o := range a.state.Owned {
		if o.Weapon == key {
			return o.now()
		}
	}
	return Weapon{}, WeaponLevel{}, false
}

// now returns the weapon, and what it is like at its level.
func (o owned) now() (Weapon, WeaponLevel, bool) {
	w, _ := o.Weapon.Get()
	level, ok := w.at(o.Level)
	return w, level, ok
}

func (a *Arsenal) damage(level WeaponLevel) float64 {
	return level.Damage * (1 + a.state.Stats.Might)
}

func (a *Arsenal) Learn(ctx script.Context, learned Learned) {
	known := false
	for i := range a.state.Owned {
		if a.state.Owned[i].Weapon == learned.Weapon {
			a.state.Owned[i].Level, known = learned.Level, true
		}
	}
	if !known {
		a.state.Owned = append(a.state.Owned, owned{Weapon: learned.Weapon, Level: learned.Level, Left: 0.3})
	}
	a.circle(ctx)
}

func (a *Arsenal) Improve(ctx script.Context, changed StatsChanged) {
	a.state.Stats = changed.Stats
	a.circle(ctx)
}

// circle tells the blades how they are now, if there are any.
func (a *Arsenal) circle(ctx script.Context) {
	for _, o := range a.state.Owned {
		w, level, ok := a.owns(o.Weapon)
		blades, there := ctx.Child("Blades")
		if ok && there && w.Does == circles {
			ctx.Send(blades.ID(), Circling{
				Blade: w.Template, Count: level.Count, Radius: level.Reach, Damage: a.damage(level), Push: level.Push,
				Speed: 190 * (1 + a.state.Stats.Haste),
			})
		}
	}
}

// Stop puts the weapons away when the hero is dead.
func (a *Arsenal) Stop(ctx script.Context, died HeroDied) {
	a.state.Over = true
	if blades, ok := ctx.Child("Blades"); ok {
		ctx.Destroy(blades.ID())
	}
}

func (a *Arsenal) SaveState() ([]byte, error) { return script.Encode(a.state) }

func (a *Arsenal) LoadState(data []byte) error { return script.Decode(data, &a.state) }
